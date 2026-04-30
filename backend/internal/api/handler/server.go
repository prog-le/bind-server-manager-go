package handler

import (
	"net/http"

	"bind-server-manager/internal/service"
	"bind-server-manager/internal/service/bind"

	"github.com/gin-gonic/gin"
)

// ServerHandler DNS 服务器 HTTP 处理器
type ServerHandler struct {
	bindMgr      *bind.BINDManager
	auditSvc     *service.AuditService
	masterHost   string
	masterPort   int
	masterUser   string
	masterPassword string
	slaveHost    string
	slavePort    int
	slaveUser    string
	slavePassword string
}

// NewServerHandler 创建服务器处理器
func NewServerHandler(
	bindMgr *bind.BINDManager,
	auditSvc *service.AuditService,
	masterHost string, masterPort int, masterUser, masterPassword string,
	slaveHost string, slavePort int, slaveUser, slavePassword string,
) *ServerHandler {
	return &ServerHandler{
		bindMgr:        bindMgr,
		auditSvc:       auditSvc,
		masterHost:     masterHost,
		masterPort:     masterPort,
		masterUser:     masterUser,
		masterPassword: masterPassword,
		slaveHost:      slaveHost,
		slavePort:      slavePort,
		slaveUser:      slaveUser,
		slavePassword:  slavePassword,
	}
}

// GetMasterStatus 获取 Master 服务器状态
func (h *ServerHandler) GetMasterStatus(c *gin.Context) {
	status, err := h.bindMgr.GetServerStatus(h.masterHost, h.masterPort, h.masterUser, h.masterPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取 Master 状态失败", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": status})
}

// GetSlaveStatus 获取 Slave 服务器状态
func (h *ServerHandler) GetSlaveStatus(c *gin.Context) {
	status, err := h.bindMgr.GetServerStatus(h.slaveHost, h.slavePort, h.slaveUser, h.slavePassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取 Slave 状态失败", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": status})
}

// ReloadAll 重新加载所有服务器
func (h *ServerHandler) ReloadAll(c *gin.Context) {
	result, err := h.bindMgr.ReloadAll(h.masterHost, h.masterPort, h.masterUser, h.masterPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "reload 失败", "detail": err.Error()})
		return
	}
	// 审计日志
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	h.auditSvc.Log(
		uint(userID.(float64)), username.(string),
		"reload", "server", "", "",
		service.WithClientIP(c.ClientIP()),
	)
	c.JSON(http.StatusOK, gin.H{"message": "已触发全量 reload", "detail": result})
}
