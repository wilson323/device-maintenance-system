package update

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler 更新处理器
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler 创建新的更新处理器
func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// UploadVersion 上传版本
func (h *Handler) UploadVersion(c *gin.Context) {
	var req struct {
		Version   string `json:"version" binding:"required"`
		Platform  string `json:"platform" binding:"required"`
		Arch      string `json:"arch" binding:"required"`
		Changelog string `json:"changelog"`
		IsStable  bool   `json:"is_stable"`
		IsRequired bool  `json:"is_required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	// 上传版本
	version, err := h.service.UploadVersion(c.Request.Context(), file, req.Version, req.Platform, req.Arch, req.Changelog, req.IsStable, req.IsRequired)
	if err != nil {
		h.logger.Error("failed to upload version", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Version uploaded successfully",
		"version": version,
	})
}

// CheckForUpdate 检查更新
func (h *Handler) CheckForUpdate(c *gin.Context) {
	var req UpdateCheck

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查更新
	response, err := h.service.CheckForUpdate(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("failed to check for update", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// DownloadFile 下载文件
func (h *Handler) DownloadFile(c *gin.Context) {
	fileName := c.Param("fileName")
	if fileName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file name is required"})
		return
	}

	// 下载文件
	if err := h.service.DownloadFile(c, fileName); err != nil {
		h.logger.Error("failed to download file", zap.String("fileName", fileName), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

// GetVersionList 获取版本列表
func (h *Handler) GetVersionList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	versions, total, err := h.service.GetVersionList(c.Request.Context(), page, pageSize)
	if err != nil {
		h.logger.Error("failed to get version list", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"versions": versions,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GetVersionInfo 获取版本信息
func (h *Handler) GetVersionInfo(c *gin.Context) {
	versionID := c.Param("versionId")
	if versionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version ID is required"})
		return
	}

	version, err := h.service.repo.GetVersionByID(c.Request.Context(), versionID)
	if err != nil {
		h.logger.Error("failed to get version info", zap.String("versionId", versionID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
		return
	}

	c.JSON(http.StatusOK, version)
}

// GetUpdateStats 获取更新统计
func (h *Handler) GetUpdateStats(c *gin.Context) {
	stats, err := h.service.GetUpdateStats(c.Request.Context())
	if err != nil {
		h.logger.Error("failed to get update stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// DeleteVersion 删除版本
func (h *Handler) DeleteVersion(c *gin.Context) {
	versionID := c.Param("versionId")
	if versionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "version ID is required"})
		return
	}

	if err := h.service.DeleteVersion(c.Request.Context(), versionID); err != nil {
		h.logger.Error("failed to delete version", zap.String("versionId", versionID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Version deleted successfully"})
}

// GetLatestVersion 获取最新版本
func (h *Handler) GetLatestVersion(c *gin.Context) {
	platform := c.Query("platform")
	arch := c.Query("arch")
	channel := c.DefaultQuery("channel", "stable")

	if platform == "" || arch == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform and arch are required"})
		return
	}

	version, err := h.service.repo.GetLatestVersion(c.Request.Context(), platform, arch, channel)
	if err != nil {
		h.logger.Error("failed to get latest version", zap.String("platform", platform), zap.String("arch", arch), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
		return
	}

	c.JSON(http.StatusOK, version)
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	update := router.Group("/updates")
	{
		update.POST("/upload", h.UploadVersion)                           // 上传新版本
		update.POST("/check", h.CheckForUpdate)                          // 检查更新
		update.GET("/download/:fileName", h.DownloadFile)                // 下载文件
		update.GET("/versions", h.GetVersionList)                         // 获取版本列表
		update.GET("/versions/:versionId", h.GetVersionInfo)              // 获取版本信息
		update.GET("/stats", h.GetUpdateStats)                            // 获取统计信息
		update.DELETE("/versions/:versionId", h.DeleteVersion)           // 删除版本
		update.GET("/latest", h.GetLatestVersion)                         // 获取最新版本
	}
}