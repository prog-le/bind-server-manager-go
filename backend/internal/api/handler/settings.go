package handler

import (
	"net/http"
	"strconv"

	"bind-server-manager/internal/service"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	svc *service.SettingsService
}

func NewSettingsHandler(svc *service.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

// GetAll 获取所有系统设置
func (h *SettingsHandler) GetAll(c *gin.Context) {
	settings, err := h.svc.GetAllSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取设置失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": settings})
}

// Update 更新单条设置
func (h *SettingsHandler) Update(c *gin.Context) {
	key := c.Param("key")
	var req struct {
		Value string `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 value 字段"})
		return
	}
	if err := h.svc.UpdateSetting(key, req.Value); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "设置已更新"})
}

// UpdateMasterServer 更新 Master 服务器配置
func (h *SettingsHandler) UpdateMasterServer(c *gin.Context) {
	var req struct {
		Host          string `json:"host" binding:"required"`
		Port          int    `json:"port"`
		User          string `json:"user" binding:"required"`
		Password      string `json:"password" binding:"required"`
		ZoneDir       string `json:"zone_dir"`
		NamedConfPath string `json:"named_conf_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if req.Port == 0 {
		req.Port = 2222
	}
	if err := h.svc.UpdateMasterServer(req.Host, req.Port, req.User, req.Password, req.ZoneDir, req.NamedConfPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Master 配置已更新"})
}

// UpdateSlaveServer 更新 Slave 服务器配置
func (h *SettingsHandler) UpdateSlaveServer(c *gin.Context) {
	var req struct {
		Host          string `json:"host" binding:"required"`
		Port          int    `json:"port"`
		User          string `json:"user" binding:"required"`
		Password      string `json:"password" binding:"required"`
		ZoneDir       string `json:"zone_dir"`
		NamedConfPath string `json:"named_conf_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if req.Port == 0 {
		req.Port = 2223
	}
	if err := h.svc.UpdateSlaveServer(req.Host, req.Port, req.User, req.Password, req.ZoneDir, req.NamedConfPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Slave 配置已更新"})
}

// ListAuditLogs 审计日志列表
func (h *SettingsHandler) ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	logs, total, err := h.svc.ListAuditLogs(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs, "total": total, "page": page, "page_size": pageSize})
}
