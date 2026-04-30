package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"bind-server-manager/internal/api"
	"bind-server-manager/internal/api/handler"
	"bind-server-manager/internal/config"
	"bind-server-manager/internal/model"
	"bind-server-manager/internal/repository"
	"bind-server-manager/internal/service"
	bindsvc "bind-server-manager/internal/service/bind"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed web/*
var webFS embed.FS

func main() {
	// ── 加载配置 ──
	cfg := config.Load()
	devMode := os.Getenv("DEV_MODE") == "true"

	// ── 数据库连接 ──
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	log.Println("✅ 数据库连接成功")

	// ── 自动迁移 ──
	if err := db.AutoMigrate(
		&model.Zone{},
		&model.Record{},
		&model.View{},
		&model.DNSServer{},
		&model.AuditLog{},
		&model.User{},
		&model.SystemSetting{},
	); err != nil {
		log.Printf("⚠️  数据库迁移警告: %v", err)
	}
	log.Println("✅ 数据库迁移完成")

	// ── 初始化默认账号（三权分立） ──
	seedUsers := []struct {
		Username string
		Password string
		Email    string
		Role     string
	}{
		{"super_admin", "super123", "super@example.com", model.RoleSuperAdmin},
		{"ops_admin", "ops123", "ops@example.com", model.RoleOpsAdmin},
		{"audit_admin", "audit123", "audit@example.com", model.RoleAuditAdmin},
	}
	for _, s := range seedUsers {
		var count int64
		db.Model(&model.User{}).Where("username = ?", s.Username).Count(&count)
		if count > 0 {
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(s.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("生成密码哈希失败: %v", err)
		}
		user := model.User{
			Username:     s.Username,
			PasswordHash: string(hash),
			Email:        s.Email,
			Role:         s.Role,
			IsActive:     true,
		}
		if err := db.Create(&user).Error; err != nil {
			log.Printf("⚠️  创建 %s 失败: %v", s.Username, err)
		} else {
			log.Printf("✅ 默认账号已创建: %s / %s（角色: %s）", s.Username, s.Password, s.Role)
		}
	}

	// ── 旧角色迁移：admin → super_admin ──
	db.Model(&model.User{}).Where("role = ?", "admin").Update("role", model.RoleSuperAdmin)

	// ── 初始化 SSH 客户端 ──
	sshClient := bindsvc.NewSSHClient(0)
	log.Println("🔧 使用真实 SSH 客户端")

	// ── 初始化 Repository ──
	zoneRepo := repository.NewZoneRepository(db)
	recordRepo := repository.NewRecordRepository(db)
	settingRepo := repository.NewSettingRepository(db)
	userRepo := repository.NewUserRepository(db)

	// ── BIND 工具 ──
	bindMgr := bindsvc.NewBINDManager(sshClient)
	zoneFileGen := bindsvc.NewZoneFileGenerator()

	// ── Service ──
	zoneSvc := service.NewZoneService(
		zoneRepo, recordRepo, bindMgr, zoneFileGen, sshClient,
		cfg.BIND.MasterSSH.Host,
		cfg.BIND.MasterSSH.Port,
		cfg.BIND.MasterSSH.User,
		cfg.BIND.MasterSSH.Password,
		cfg.BIND.ZoneDir,
		cfg.BIND.NamedConfLocal,
	)
	settingsSvc := service.NewSettingsService(settingRepo, userRepo, db)

	// ── 审计服务 ──
	auditSvc := service.NewAuditService(db)

	// ── Handler ──
	zoneH := handler.NewZoneHandler(zoneSvc, auditSvc)
	recordH := handler.NewRecordHandler(zoneSvc, auditSvc)
	statsH := handler.NewStatsHandler(zoneRepo, recordRepo)
	serverH := handler.NewServerHandler(
		bindMgr,
		auditSvc,
		cfg.BIND.MasterSSH.Host, cfg.BIND.MasterSSH.Port, cfg.BIND.MasterSSH.User, cfg.BIND.MasterSSH.Password,
		cfg.BIND.SlaveSSH.Host, cfg.BIND.SlaveSSH.Port, cfg.BIND.SlaveSSH.User, cfg.BIND.SlaveSSH.Password,
	)
	authH := handler.NewAuthHandler(db, cfg.JWT.Secret, settingsSvc, auditSvc)
	settingsH := handler.NewSettingsHandler(settingsSvc)
	userH := handler.NewUserHandler(settingsSvc)

	// ── 路由 ──
	router := api.SetupRouter(zoneH, recordH, serverH, statsH, authH, settingsH, userH, cfg.JWT.Secret)

	// ── 前端静态文件（生产模式） ──
	if !devMode {
		// SPA fallback: 所有非 /api 路径返回 index.html
		router.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
				return
			}
			// 尝试返回静态文件，不存在则返回 index.html
			path := strings.TrimPrefix(c.Request.URL.Path, "/")
			if data, err := webFS.ReadFile("web/" + path); err == nil {
				// 根据扩展名设置 Content-Type
				ext := ""
				if idx := strings.LastIndex(path, "."); idx >= 0 {
					ext = path[idx:]
				}
				contentType := map[string]string{
					".js": "application/javascript", ".css": "text/css",
					".png": "image/png", ".svg": "image/svg+xml",
					".ico": "image/x-icon", ".woff2": "font/woff2",
				}[ext]
				if contentType != "" {
					c.Data(http.StatusOK, contentType, data)
				} else {
					c.Data(http.StatusOK, "text/html; charset=utf-8", data)
				}
				return
			}
			// SPA fallback: 返回 index.html
			indexData, err := webFS.ReadFile("web/index.html")
			if err != nil {
				c.String(http.StatusNotFound, "Not Found")
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", indexData)
		})
		log.Println("🌐 生产模式: 内嵌前端已启用")
	} else {
		log.Println("🔧 开发模式: 前端由 Vite 提供 (localhost:5173)")
	}

	// ── 启动 HTTP 服务器 ──
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("🚀 BIND Manager API 启动于 %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
