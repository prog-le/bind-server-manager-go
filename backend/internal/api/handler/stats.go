package handler

import (
	"net/http"

	"bind-server-manager/internal/repository"

	"github.com/gin-gonic/gin"
)

// StatsHandler 统计数据处理器
type StatsHandler struct {
	zoneRepo   *repository.ZoneRepository
	recordRepo *repository.RecordRepository
}

// NewStatsHandler 创建统计处理器
func NewStatsHandler(zoneRepo *repository.ZoneRepository, recordRepo *repository.RecordRepository) *StatsHandler {
	return &StatsHandler{zoneRepo: zoneRepo, recordRepo: recordRepo}
}

type DashboardStats struct {
	TotalZones     int    `json:"total_zones"`
	ActiveZones    int    `json:"active_zones"`
	TotalRecords   int64  `json:"total_records"`
	ServerCount    int    `json:"server_count"`
	OnlineServers  int    `json:"online_servers"`
	PendingChanges int64  `json:"pending_changes"`
	ServerStatus   string `json:"server_status"` // overall status description
}

// GetStats 获取仪表盘统计数据
func (h *StatsHandler) GetStats(c *gin.Context) {
	stats := DashboardStats{}

	// 所有 zone 数
	zones, total, err := h.zoneRepo.List(1, 1000, "")
	if err == nil {
		stats.TotalZones = int(total)
		// 活跃 zone 数
		activeCount := 0
		for _, z := range zones {
			if z.Status == "active" {
				activeCount++
			}
		}
		stats.ActiveZones = activeCount
	}

	// 所有记录数（粗略统计）
	recordCount := int64(0)
	for _, z := range zones {
		recs, err := h.recordRepo.ListByZoneID(z.ID, "", nil)
		if err == nil {
			recordCount += int64(len(recs))
		}
	}
	stats.TotalRecords = recordCount

	// 服务器数量（暂时返回固定值，后续从 DB 读取）
	stats.ServerCount = 2
	stats.OnlineServers = 0
	stats.PendingChanges = 0
	stats.ServerStatus = ""

	c.JSON(http.StatusOK, gin.H{"data": stats})
}
