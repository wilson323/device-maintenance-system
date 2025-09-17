package update

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"github.com/patrickmn/go-cache"
)

// Repository 更新数据仓库
type Repository struct {
	db    *gorm.DB
	cache *cache.Cache
}

// NewRepository 创建新的更新仓库
func NewRepository(db *gorm.DB, cache *cache.Cache) *Repository {
	return &Repository{
		db:    db,
		cache: cache,
	}
}

// CreateVersion 创建版本
func (r *Repository) CreateVersion(ctx context.Context, version *Version) error {
	return r.db.WithContext(ctx).Create(version).Error
}

// GetVersionByID 根据ID获取版本
func (r *Repository) GetVersionByID(ctx context.Context, id string) (*Version, error) {
	var version Version
	err := r.db.WithContext(ctx).First(&version, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

// GetVersionByVersion 根据版本号获取版本
func (r *Repository) GetVersionByVersion(ctx context.Context, version string) (*Version, error) {
	var v Version
	err := r.db.WithContext(ctx).First(&v, "version = ?", version).Error
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// GetLatestVersion 获取最新版本
func (r *Repository) GetLatestVersion(ctx context.Context, platform, arch, channel string) (*Version, error) {
	cacheKey := fmt.Sprintf("latest_version:%s:%s:%s", platform, arch, channel)

	if cached, found := r.cache.Get(cacheKey); found {
		return cached.(*Version), nil
	}

	var version Version
	query := r.db.WithContext(ctx).Model(&Version{}).
		Where("platform = ? AND arch = ?", platform, arch)

	if channel == "stable" {
		query = query.Where("is_stable = ?", true)
	}

	err := query.Order("release_date DESC").First(&version).Error
	if err != nil {
		return nil, err
	}

	r.cache.Set(cacheKey, &version, 5*time.Minute)
	return &version, nil
}

// GetAvailableVersions 获取可用版本列表
func (r *Repository) GetAvailableVersions(ctx context.Context, platform, arch string, limit int) ([]*Version, error) {
	var versions []*Version
	err := r.db.WithContext(ctx).
		Where("platform = ? AND arch = ?", platform, arch).
		Order("release_date DESC").
		Limit(limit).
		Find(&versions).Error
	return versions, err
}

// CheckForUpdate 检查更新
func (r *Repository) CheckForUpdate(ctx context.Context, req *UpdateCheck) (*UpdateResponse, error) {
	latest, err := r.GetLatestVersion(ctx, req.Platform, req.Arch, req.Channel)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &UpdateResponse{HasUpdate: false}, nil
		}
		return nil, err
	}

	// 检查版本兼容性
	if latest.MinVersion != "" && req.CurrentVersion < latest.MinVersion {
		return &UpdateResponse{
			HasUpdate:    true,
			Version:      latest,
			DownloadURL:   latest.DownloadURL,
			Changelog:    latest.Changelog,
			IsRequired:   latest.IsRequired,
			UpdateSize:   latest.FileSize,
			MD5:          latest.MD5,
			SHA256:       latest.SHA256,
		}, nil
	}

	// 检查是否需要更新
	if latest.Version > req.CurrentVersion {
		return &UpdateResponse{
			HasUpdate:    true,
			Version:      latest,
			DownloadURL:   latest.DownloadURL,
			Changelog:    latest.Changelog,
			IsRequired:   latest.IsRequired,
			UpdateSize:   latest.FileSize,
			MD5:          latest.MD5,
			SHA256:       latest.SHA256,
		}, nil
	}

	return &UpdateResponse{HasUpdate: false}, nil
}

// CreateDownloadRecord 创建下载记录
func (r *Repository) CreateDownloadRecord(ctx context.Context, record *DownloadRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetUpdateStats 获取更新统计
func (r *Repository) GetUpdateStats(ctx context.Context) (*UpdateStats, error) {
	cacheKey := "update_stats"

	if cached, found := r.cache.Get(cacheKey); found {
		return cached.(*UpdateStats), nil
	}

	stats := &UpdateStats{
		PlatformStats: make(map[string]int64),
		VersionStats:  make(map[string]int64),
	}

	// 总下载量
	var totalDownloads int64
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Where("status = ?", "success").
		Count(&totalDownloads)
	stats.TotalDownloads = totalDownloads

	// 今日下载量
	var todayDownloads int64
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Where("status = ? AND DATE(downloaded_at) = DATE(?)", "success", time.Now()).
		Count(&todayDownloads)
	stats.DownloadsToday = todayDownloads

	// 本周下载量
	var weekDownloads int64
	weekAgo := time.Now().AddDate(0, 0, -7)
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Where("status = ? AND downloaded_at >= ?", "success", weekAgo).
		Count(&weekDownloads)
	stats.DownloadsThisWeek = weekDownloads

	// 本月下载量
	var monthDownloads int64
	monthAgo := time.Now().AddDate(0, -1, 0)
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Where("status = ? AND downloaded_at >= ?", "success", monthAgo).
		Count(&monthDownloads)
	stats.DownloadsThisMonth = monthDownloads

	// 平台统计
	var platformStats []struct {
		Platform string
		Count    int64
	}
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Select("platform, COUNT(*) as count").
		Where("status = ?", "success").
		Group("platform").
		Scan(&platformStats)
	for _, stat := range platformStats {
		stats.PlatformStats[stat.Platform] = stat.Count
	}

	// 版本统计
	var versionStats []struct {
		Version string
		Count   int64
	}
	r.db.WithContext(ctx).Model(&DownloadRecord{}).
		Select("v.version, COUNT(d.id) as count").
		Joins("JOIN versions v ON v.id = d.version_id").
		Where("d.status = ?", "success").
		Group("v.version").
		Scan(&versionStats)
	for _, stat := range versionStats {
		stats.VersionStats[stat.Version] = stat.Count
	}

	// 最新版本
	latest, err := r.GetLatestVersion(ctx, "windows", "amd64", "stable")
	if err == nil {
		stats.LatestVersion = latest
	}

	r.cache.Set(cacheKey, stats, 10*time.Minute)
	return stats, nil
}

// DeleteVersion 删除版本
func (r *Repository) DeleteVersion(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Version{}, "id = ?", id).Error
}

// UpdateVersion 更新版本信息
func (r *Repository) UpdateVersion(ctx context.Context, version *Version) error {
	return r.db.WithContext(ctx).Save(version).Error
}

// ListVersions 列出版本
func (r *Repository) ListVersions(ctx context.Context, page, pageSize int) ([]*Version, int64, error) {
	var versions []*Version
	var total int64

	offset := (page - 1) * pageSize

	// 获取总数
	r.db.WithContext(ctx).Model(&Version{}).Count(&total)

	// 获取分页数据
	err := r.db.WithContext(ctx).
		Order("release_date DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&versions).Error

	return versions, total, err
}