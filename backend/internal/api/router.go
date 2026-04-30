package api

import (
	"bind-server-manager/internal/api/handler"
	"bind-server-manager/internal/api/middleware"
	"bind-server-manager/internal/model"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter 配置所有路由
func SetupRouter(
	zoneH *handler.ZoneHandler,
	recordH *handler.RecordHandler,
	serverH *handler.ServerHandler,
	statsH *handler.StatsHandler,
	authH *handler.AuthHandler,
	settingsH *handler.SettingsHandler,
	userH *handler.UserHandler,
	jwtSecret string,
) *gin.Engine {
	r := gin.Default()

	// ── 跨域配置 ──
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// ── 公开只读端点（无需认证） ──
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "bind-server-manager"})
	})
	r.GET("/api/stats", statsH.GetStats)
	r.GET("/api/servers/master/status", serverH.GetMasterStatus)
	r.GET("/api/servers/slave/status", serverH.GetSlaveStatus)
	r.POST("/api/auth/login", authH.Login)

	// ── 需要认证的路由 ──
	api := r.Group("/api")
	api.Use(middleware.JWTAuth(jwtSecret))
	{
		// ── 修改密码（所有角色均可） ──
		api.PUT("/auth/password", authH.ChangePassword)

		// ── Zone 管理（所有人可读，可写角色可写） ──
		zones := api.Group("/zones")
		{
			zones.GET("", zoneH.ListZones)
			zones.GET("/:id", zoneH.GetZone)
			zones.GET("/:id/validate", zoneH.ValidateZone)
			zones.GET("/:id/health", zoneH.CheckHealth)
			zones.GET("/:id/records", recordH.ListRecords)

			zones.POST("", middleware.RequireWrite(), zoneH.CreateZone)
			zones.DELETE("/:id", middleware.RequireWrite(), zoneH.DeleteZone)
			zones.POST("/:id/reload", middleware.RequireWrite(), zoneH.ReloadZone)
			zones.POST("/:id/records", middleware.RequireWrite(), recordH.CreateRecord)
		}

		// ── 记录管理 ──
		records := api.Group("/records")
		{
			records.PUT("/:id", middleware.RequireWrite(), recordH.UpdateRecord)
			records.DELETE("/:id", middleware.RequireWrite(), recordH.DeleteRecord)
		}

		// ── 服务器管理 ──
		servers := api.Group("/servers")
		{
			servers.POST("/reload", middleware.RequireWrite(), serverH.ReloadAll)
			servers.PUT("/master", middleware.RequireRole(model.RoleSuperAdmin), settingsH.UpdateMasterServer)
			servers.PUT("/slave", middleware.RequireRole(model.RoleSuperAdmin), settingsH.UpdateSlaveServer)
		}

		// ── 系统设置（仅 super_admin） ──
		settings := api.Group("/settings")
		settings.Use(middleware.RequireRole(model.RoleSuperAdmin))
		{
			settings.GET("", settingsH.GetAll)
			settings.PUT("/:key", settingsH.Update)
		}

		// ── 用户管理（仅 super_admin） ──
		users := api.Group("/users")
		users.Use(middleware.RequireRole(model.RoleSuperAdmin))
		{
			users.GET("", userH.List)
			users.POST("", userH.Create)
			users.PUT("/:id", userH.Update)
			users.DELETE("/:id", userH.Delete)
		}

		// ── 审计日志（super_admin + audit_admin） ──
		api.GET("/audit-logs", middleware.RequireRole(model.RoleSuperAdmin, model.RoleAuditAdmin), settingsH.ListAuditLogs)
	}

	return r
}
