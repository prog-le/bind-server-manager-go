package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"bind-server-manager/internal/model"
	"bind-server-manager/internal/service"

	"github.com/gin-gonic/gin"
)

// RecordHandler DNS 记录 HTTP 处理器
type RecordHandler struct {
	svc      *service.ZoneService
	auditSvc *service.AuditService
}

// NewRecordHandler 创建记录处理器
func NewRecordHandler(svc *service.ZoneService, auditSvc *service.AuditService) *RecordHandler {
	return &RecordHandler{svc: svc, auditSvc: auditSvc}
}

// CreateRecord 创建 DNS 记录
func (h *RecordHandler) CreateRecord(c *gin.Context) {
	zoneID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	var record model.Record
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误", "detail": err.Error()})
		return
	}

	record.ZoneID = uint(zoneID)

	if err := h.svc.AddRecord(&record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建记录失败", "detail": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	h.auditSvc.Log(
		uint(userID.(float64)), username.(string),
		"create", "record", fmt.Sprint(record.ID), record.Name+" "+string(record.Type),
		service.WithNewValue(record.Value),
		service.WithClientIP(c.ClientIP()),
	)
	c.JSON(http.StatusCreated, gin.H{"message": "记录创建成功", "data": record})
}

// UpdateRecord 更新 DNS 记录
func (h *RecordHandler) UpdateRecord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录 ID"})
		return
	}

	var record model.Record
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误", "detail": err.Error()})
		return
	}

	record.ID = uint(id)

	if err := h.svc.UpdateRecord(&record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败", "detail": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	h.auditSvc.Log(
		uint(userID.(float64)), username.(string),
		"update", "record", fmt.Sprint(record.ID), record.Name+" "+string(record.Type),
		service.WithNewValue(record.Value),
		service.WithClientIP(c.ClientIP()),
	)
	c.JSON(http.StatusOK, gin.H{"message": "记录已更新", "data": record})
}

// DeleteRecord 删除 DNS 记录
func (h *RecordHandler) DeleteRecord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录 ID"})
		return
	}

	if err := h.svc.DeleteRecord(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	h.auditSvc.Log(
		uint(userID.(float64)), username.(string),
		"delete", "record", fmt.Sprint(id), "",
		service.WithClientIP(c.ClientIP()),
	)
	c.JSON(http.StatusOK, gin.H{"message": "记录已删除"})
}

// ListRecords 获取 Zone 下的所有记录
func (h *RecordHandler) ListRecords(c *gin.Context) {
	zoneID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 Zone ID"})
		return
	}

	recordType := c.Query("type")

	records, err := h.svc.ListRecords(uint(zoneID), recordType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": records, "total": len(records)})
}
