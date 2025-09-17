package update

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Service 更新服务
type Service struct {
	repo   *Repository
	logger *zap.Logger
	config *UpdateConfig
}

// NewService 创建新的更新服务
func NewService(repo *Repository, logger *zap.Logger, config *UpdateConfig) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
		config: config,
	}
}

// UploadVersion 上传版本
func (s *Service) UploadVersion(ctx context.Context, file *multipart.FileHeader, version, platform, arch, changelog string, isStable, isRequired bool) (*Version, error) {
	// 验证平台
	if !s.isPlatformAllowed(platform) {
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}

	// 验证文件大小
	if file.Size > s.config.MaxFileSize {
		return nil, fmt.Errorf("file too large: %d bytes (max: %d bytes)", file.Size, s.config.MaxFileSize)
	}

	// 验证文件类型
	if !s.isValidFileFormat(file.Filename) {
		return nil, fmt.Errorf("invalid file format: %s", file.Filename)
	}

	// 生成文件路径
	fileName := fmt.Sprintf("device-maintenance-client-%s-%s-%s.%s", version, platform, arch, s.getFileExtension(platform))
	filePath := filepath.Join(s.config.StoragePath, fileName)

	// 确保目录存在
	if err := os.MkdirAll(s.config.StoragePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// 保存文件
	if err := s.saveFile(file, filePath); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// 计算文件哈希
	md5Hash, sha256Hash, err := s.calculateFileHashes(filePath)
	if err != nil {
		os.Remove(filePath) // 清理文件
		return nil, fmt.Errorf("failed to calculate file hashes: %w", err)
	}

	// 解析版本号
	buildNumber, err := s.extractBuildNumber(version)
	if err != nil {
		s.logger.Warn("failed to extract build number", zap.Error(err))
		buildNumber = 0
	}

	// 创建版本记录
	versionRecord := &Version{
		ID:          uuid.New().String(),
		Version:     version,
		BuildNumber: buildNumber,
		ReleaseDate: time.Now(),
		Platform:    platform,
		Arch:        arch,
		FileSize:    file.Size,
		FileName:    fileName,
		FilePath:    filePath,
		MD5:         md5Hash,
		SHA256:      sha256Hash,
		DownloadURL: fmt.Sprintf("/api/v1/updates/download/%s", fileName),
		Changelog:   changelog,
		IsStable:    isStable,
		IsRequired:  isRequired,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateVersion(ctx, versionRecord); err != nil {
		os.Remove(filePath) // 清理文件
		return nil, fmt.Errorf("failed to create version record: %w", err)
	}

	s.logger.Info("version uploaded successfully",
		zap.String("version", version),
		zap.String("platform", platform),
		zap.String("arch", arch),
		zap.Int64("size", file.Size))

	return versionRecord, nil
}

// CheckForUpdate 检查更新
func (s *Service) CheckForUpdate(ctx context.Context, req *UpdateCheck) (*UpdateResponse, error) {
	return s.repo.CheckForUpdate(ctx, req)
}

// DownloadFile 下载文件
func (s *Service) DownloadFile(c *gin.Context, fileName string) error {
	filePath := filepath.Join(s.config.StoragePath, fileName)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", fileName)
	}

	// 获取版本信息
	version, err := s.repo.GetVersionByVersion(c.Request.Context(), s.extractVersionFromFilename(fileName))
	if err != nil {
		return fmt.Errorf("version not found: %w", err)
	}

	// 设置响应头
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", strconv.FormatInt(version.FileSize, 10))
	c.Header("Cache-Control", "no-cache")
	c.Header("MD5", version.MD5)
	c.Header("X-SHA256", version.SHA256)

	// 创建下载记录
	record := &DownloadRecord{
		ID:           uuid.New().String(),
		VersionID:    version.ID,
		IPAddress:    c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
		Platform:     version.Platform,
		Arch:         version.Arch,
		DownloadedAt: time.Now(),
		Status:       "success",
		BytesSent:    version.FileSize,
		CreatedAt:    time.Now(),
	}

	// 异步创建下载记录
	go func() {
		if err := s.repo.CreateDownloadRecord(c.Request.Context(), record); err != nil {
			s.logger.Error("failed to create download record", zap.Error(err))
		}
	}()

	// 流式传输文件
	c.File(filePath)
	return nil
}

// GetVersionList 获取版本列表
func (s *Service) GetVersionList(ctx context.Context, page, pageSize int) ([]*Version, int64, error) {
	return s.repo.ListVersions(ctx, page, pageSize)
}

// GetUpdateStats 获取更新统计
func (s *Service) GetUpdateStats(ctx context.Context) (*UpdateStats, error) {
	return s.repo.GetUpdateStats(ctx)
}

// DeleteVersion 删除版本
func (s *Service) DeleteVersion(ctx context.Context, id string) error {
	version, err := s.repo.GetVersionByID(ctx, id)
	if err != nil {
		return err
	}

	// 删除文件
	if err := os.Remove(version.FilePath); err != nil {
		s.logger.Error("failed to delete file", zap.String("path", version.FilePath), zap.Error(err))
	}

	// 删除数据库记录
	return s.repo.DeleteVersion(ctx, id)
}

// CleanupOldVersions 清理旧版本
func (s *Service) CleanupOldVersions(ctx context.Context) error {
	if !s.config.CleanupOldVersions {
		return nil
	}

	versions, _, err := s.repo.ListVersions(ctx, 1, 100)
	if err != nil {
		return err
	}

	// 保留最新版本，删除其他版本
	if len(versions) > s.config.KeepVersionsCount {
		for i := s.config.KeepVersionsCount; i < len(versions); i++ {
			if err := s.DeleteVersion(ctx, versions[i].ID); err != nil {
				s.logger.Error("failed to delete old version", zap.String("version", versions[i].Version), zap.Error(err))
			}
		}
	}

	return nil
}

// 私有方法

func (s *Service) isPlatformAllowed(platform string) bool {
	for _, p := range s.config.AllowedPlatforms {
		if strings.EqualFold(p, platform) {
			return true
		}
	}
	return false
}

func (s *Service) isValidFileFormat(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".exe" || ext == ".dmg" || ext == ".appimage" || ext == ".zip" || ext == ".tar.gz"
}

func (s *Service) getFileExtension(platform string) string {
	switch strings.ToLower(platform) {
	case "windows":
		return "exe"
	case "macos":
		return "dmg"
	case "linux":
		return "appimage"
	default:
		return "zip"
	}
}

func (s *Service) saveFile(file *multipart.FileHeader, filePath string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (s *Service) calculateFileHashes(filePath string) (string, string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	// 计算MD5
	md5Hash := md5.New()
	if _, err := io.Copy(md5Hash, file); err != nil {
		return "", "", err
	}
	md5Sum := hex.EncodeToString(md5Hash.Sum(nil))

	// 计算SHA256
	_, err = file.Seek(0, 0)
	if err != nil {
		return "", "", err
	}

	sha256Hash := sha256.New()
	if _, err := io.Copy(sha256Hash, file); err != nil {
		return "", "", err
	}
	sha256Sum := hex.EncodeToString(sha256Hash.Sum(nil))

	return md5Sum, sha256Sum, nil
}

func (s *Service) extractBuildNumber(version string) (int, error) {
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return 0, fmt.Errorf("invalid version format")
	}

	buildStr := parts[len(parts)-1]
	buildNum, err := strconv.Atoi(buildStr)
	if err != nil {
		return 0, err
	}

	return buildNum, nil
}

func (s *Service) extractVersionFromFilename(filename string) string {
	// 从文件名中提取版本号，例如: device-maintenance-client-1.0.0-windows-amd64.exe
	parts := strings.Split(filename, "-")
	if len(parts) < 3 {
		return ""
	}

	// 版本号通常是第三个部分
	for _, part := range parts {
		// 检查是否包含版本号格式 (x.x.x)
		if strings.Count(part, ".") >= 2 {
			// 移除文件扩展名
			version := strings.Split(part, ".")[0]
			return part
		}
	}

	return ""
}