package update

import (
	"time"
)

// Version 版本信息
type Version struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Version     string    `json:"version" gorm:"unique;not null"`
	BuildNumber int       `json:"build_number"`
	ReleaseDate time.Time `json:"release_date"`
	Platform    string    `json:"platform"` // windows, macos, linux
	Arch        string    `json:"arch"`     // amd64, arm64
	FileSize    int64     `json:"file_size"`
	FileName    string    `json:"file_name"`
	FilePath    string    `json:"file_path"`
	MD5         string    `json:"md5"`
	SHA256      string    `json:"sha256"`
	DownloadURL string    `json:"download_url"`
	Changelog   string    `json:"changelog"`
	IsStable    bool      `json:"is_stable" gorm:"default:true"`
	IsRequired  bool      `json:"is_required" gorm:"default:false"`
	MinVersion  string    `json:"min_version"` // 最低兼容版本
	MaxVersion  string    `json:"max_version"` // 最高兼容版本
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DownloadRecord 下载记录
type DownloadRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	VersionID    string    `json:"version_id"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	Platform     string    `json:"platform"`
	Arch         string    `json:"arch"`
	DownloadedAt time.Time `json:"downloaded_at"`
	Status       string    `json:"status"` // success, failed, partial
	BytesSent    int64     `json:"bytes_sent"`
	Error        string    `json:"error"`
	CreatedAt    time.Time `json:"created_at"`
}

// UpdateCheck 更新检查请求
type UpdateCheck struct {
	CurrentVersion string `json:"current_version" binding:"required"`
	Platform       string `json:"platform" binding:"required"`
	Arch           string `json:"arch" binding:"required"`
	Channel        string `json:"channel" binding:"required"` // stable, beta, alpha
}

// UpdateResponse 更新检查响应
type UpdateResponse struct {
	HasUpdate    bool     `json:"has_update"`
	Version      *Version `json:"version,omitempty"`
	DownloadURL   string   `json:"download_url,omitempty"`
	Changelog    string   `json:"changelog,omitempty"`
	IsRequired   bool     `json:"is_required"`
	UpdateSize   int64    `json:"update_size"`
	MD5          string   `json:"md5"`
	SHA256       string   `json:"sha256"`
}

// UpdateStats 更新统计
type UpdateStats struct {
	TotalDownloads    int64             `json:"total_downloads"`
	DownloadsToday    int64             `json:"downloads_today"`
	DownloadsThisWeek int64             `json:"downloads_this_week"`
	DownloadsThisMonth int64            `json:"downloads_this_month"`
	PlatformStats     map[string]int64  `json:"platform_stats"`
	VersionStats      map[string]int64  `json:"version_stats"`
	LatestVersion     *Version          `json:"latest_version"`
}

// UpdateConfig 更新配置
type UpdateConfig struct {
	EnableAutoUpdate    bool   `json:"enable_auto_update" yaml:"enable_auto_update"`
	CheckInterval       int    `json:"check_interval" yaml:"check_interval"` // 分钟
	MaxConcurrentDownloads int  `json:"max_concurrent_downloads" yaml:"max_concurrent_downloads"`
	StoragePath         string `json:"storage_path" yaml:"storage_path"`
	MaxFileSize         int64  `json:"max_file_size" yaml:"max_file_size"` // bytes
	AllowedPlatforms    []string `json:"allowed_platforms" yaml:"allowed_platforms"`
	CleanupOldVersions  bool   `json:"cleanup_old_versions" yaml:"cleanup_old_versions"`
	KeepVersionsCount   int    `json:"keep_versions_count" yaml:"keep_versions_count"`
}