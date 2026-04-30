package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"bind-server-manager/internal/model"
	"bind-server-manager/internal/service"

	"github.com/gin-gonic/gin"
)

// ZoneHandler Zone HTTP 处理器
type ZoneHandler struct {
	svc      *service.ZoneService
	auditSvc *service.AuditService
}

// NewZoneHandler 创建 Zone 处理器
func NewZoneHandler(svc *service.ZoneService, auditSvc *service.AuditService) *ZoneHandler {
	return &ZoneHandler{svc: svc, auditSvc: auditSvc}
}

// CreateZone 创建 Zone
func (h *ZoneHandler) CreateZone(c *gin.Context) {
	var zone model.Zone
	if err := c.ShouldBindJSON(&zone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误", "detail": err.Error()})
		return
	}

	if err := h.svc.CreateZone(&zone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败", "detail": err.Error()})
		return
	}

	// 审计日志
		userID, _ := c.Get("user_id")
		username, _ := c.Get("username")
		h.auditSvc.Log(
			uint(userID.(float64)), username.(string),
			"create", "zone", fmt.Sprint(zone.ID), zone.Name,
			service.WithClientIP(c.ClientIP()),
		)
		c.JSON(http.StatusCreated, gin.H{"message": "Zone 创建成功", "data": zone})
}

// GetZone 获取 Zone 详情
func (h *ZoneHandler) GetZone(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	zone, err := h.svc.GetZone(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Zone 不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": zone})
}

// ListZones 获取 Zone 列表
func (h *ZoneHandler) ListZones(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	zones, total, err := h.svc.ListZones(page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       zones,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
	})
}

// DeleteZone 删除 Zone
func (h *ZoneHandler) DeleteZone(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	if err := h.svc.DeleteZone(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败", "detail": err.Error()})
		return
	}

	// 审计日志（删除前 zone 对象已不可用，从请求中获取）
		zone, _ := h.svc.GetZone(uint(id))
		zoneName := ""
		if zone != nil {
			zoneName = zone.Name
		}
		userID, _ := c.Get("user_id")
		username, _ := c.Get("username")
		h.auditSvc.Log(
			uint(userID.(float64)), username.(string),
			"delete", "zone", fmt.Sprint(id), zoneName,
			service.WithClientIP(c.ClientIP()),
		)
		c.JSON(http.StatusOK, gin.H{"message": "Zone 已删除"})
}

// ReloadZone 重新加载 Zone
func (h *ZoneHandler) ReloadZone(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	if err := h.svc.ReloadZone(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "reload 失败", "detail": err.Error()})
		return
	}

	// 审计日志
		zone, _ := h.svc.GetZone(uint(id))
		zoneName := ""
		if zone != nil {
			zoneName = zone.Name
		}
		userID, _ := c.Get("user_id")
		username, _ := c.Get("username")
		h.auditSvc.Log(
			uint(userID.(float64)), username.(string),
			"reload", "zone", fmt.Sprint(id), zoneName,
			service.WithClientIP(c.ClientIP()),
		)
		c.JSON(http.StatusOK, gin.H{"message": "Zone 已重新加载"})
}

// CheckHealth 检查 Zone 健康状态
func (h *ZoneHandler) CheckHealth(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	status, err := h.svc.CheckZoneHealth(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查失败", "detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": status})
}

// ValidateZone 检查 Zone 配置一致性
func (h *ZoneHandler) ValidateZone(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	result, err := h.svc.ValidateZone(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校验失败", "detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}
