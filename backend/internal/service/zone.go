package service

import (
	"fmt"
	"log"
	"net"
	"strings"

	"bind-server-manager/internal/model"
	"bind-server-manager/internal/repository"
	bindsvc "bind-server-manager/internal/service/bind"
)

// ZoneService Zone 业务逻辑层
type ZoneService struct {
	zoneRepo   *repository.ZoneRepository
	recordRepo *repository.RecordRepository
	bindMgr    *bindsvc.BINDManager
	gen        *bindsvc.ZoneFileGenerator
	ssh        bindsvc.SSHClient

	masterHost     string
	masterPort     int
	masterUser     string
	masterPassword string
	zoneDir        string
	bindConfigPath string
}

// NewZoneService 创建 Zone 服务
func NewZoneService(
	zoneRepo *repository.ZoneRepository,
	recordRepo *repository.RecordRepository,
	bindMgr *bindsvc.BINDManager,
	gen *bindsvc.ZoneFileGenerator,
	ssh bindsvc.SSHClient,
	masterHost string,
	masterPort int,
	masterUser, masterPassword, zoneDir, bindConfigPath string,
) *ZoneService {
	return &ZoneService{
		zoneRepo:       zoneRepo,
		recordRepo:     recordRepo,
		bindMgr:        bindMgr,
		gen:            gen,
		ssh:            ssh,
		masterHost:     masterHost,
		masterPort:     masterPort,
		masterUser:     masterUser,
		masterPassword: masterPassword,
		zoneDir:        zoneDir,
		bindConfigPath: bindConfigPath,
	}
}

// CreateZone 创建 Zone 并生成区文件
func (s *ZoneService) CreateZone(zone *model.Zone) error {
	// 默认值
	if zone.SerialNumber == 0 {
		zone.SerialNumber = 2026043001
	}
	if zone.DefaultTTL == 0 {
		zone.DefaultTTL = 3600
	}
	if zone.Refresh == 0 {
		zone.Refresh = 7200
	}
	if zone.ForwardPolicy == "" {
		zone.ForwardPolicy = string(model.ForwardPolicyOnly)
	}

	// Forward Zone 校验：forwarders 必须是合法 IP 地址
	if zone.ZoneType == "forward" {
		if zone.Forwarders == "" {
			return fmt.Errorf("Forward Zone 必须指定转发目标 IP")
		}
		for _, ip := range strings.Split(zone.Forwarders, ",") {
			ip = strings.TrimSpace(ip)
			if net.ParseIP(ip) == nil {
				return fmt.Errorf("转发目标 '%s' 不是合法的 IP 地址", ip)
			}
		}
	}

	if err := s.zoneRepo.Create(zone); err != nil {
		return fmt.Errorf("创建 Zone 失败: %w", err)
	}

	if zone.ZoneType == "forward" {
		// Forward Zone：不需要 SOA/NS/区文件，只需在 named.conf 中注册
		if err := s.bindMgr.ConfigureForwardZone(
			s.masterHost, s.masterPort, s.masterUser, s.masterPassword,
			zone.Name, zone.Forwarders, zone.ForwardPolicy, s.bindConfigPath,
		); err != nil {
			log.Printf("⚠️  Forward Zone 注册失败 (zone=%s): %v", zone.Name, err)
		}
		return nil
	}

	// 普通 Zone（master/slave）：自动生成根 NS 记录
	if zone.PrimaryNS != "" {
		autoRecords := []model.Record{
			{
				ZoneID:  zone.ID,
				Name:    "@",
				Type:    model.RecordTypeNS,
				Value:   zone.PrimaryNS,
				TTL:     int(zone.DefaultTTL),
				Comment: "自动生成",
			},
		}

		// 如果 NS 指向同 zone 内的域名，需自动生成 glue A 记录
		nsTarget := zone.PrimaryNS
		if !strings.HasSuffix(nsTarget, ".") {
			nsTarget = nsTarget + "."
		}
		zoneName := zone.Name
		if !strings.HasSuffix(zoneName, ".") {
			zoneName = zoneName + "."
		}
		if nsTarget == zoneName || strings.HasSuffix(nsTarget, "."+zoneName) {
			glueName := strings.TrimSuffix(zone.PrimaryNS, "."+zone.Name)
			autoRecords = append(autoRecords, model.Record{
				ZoneID:  zone.ID,
				Name:    glueName,
				Type:    model.RecordTypeA,
				Value:   "127.0.0.1",
				TTL:     int(zone.DefaultTTL),
				Comment: "Glue 记录（自动生成）",
			})
		}

		if err := s.recordRepo.BatchCreate(autoRecords); err != nil {
			log.Printf("⚠️  自动生成 NS 记录失败 (zone=%s): %v", zone.Name, err)
		}
	}

	// 生成并下发初始区文件
	if err := s.SyncZoneFile(zone.ID); err != nil {
		log.Printf("⚠️  初始区文件下发失败 (zone=%s): %v", zone.Name, err)
	}

	// 在 BIND 中注册新 Zone（追加到 named.conf.local + rndc reconfig）
	zoneFilePath := fmt.Sprintf("%s/db.%s", s.zoneDir, zone.Name)
	if err := s.bindMgr.ConfigureZone(
		s.masterHost, s.masterPort, s.masterUser, s.masterPassword,
		zone.Name, zoneFilePath, s.bindConfigPath,
	); err != nil {
		log.Printf("⚠️  BIND 注册 Zone 失败 (zone=%s): %v", zone.Name, err)
	}

	return nil
}

// GetZone 获取 Zone 详情
func (s *ZoneService) GetZone(id uint) (*model.Zone, error) {
	return s.zoneRepo.GetByID(id)
}

// ListZones 获取 Zone 列表
func (s *ZoneService) ListZones(page, pageSize int, status string) ([]model.Zone, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.zoneRepo.List(page, pageSize, status)
}

// DeleteZone 删除 Zone（含 BIND 配置清理）
func (s *ZoneService) DeleteZone(id uint) error {
	zone, err := s.zoneRepo.GetByID(id)
	if err != nil {
		return s.zoneRepo.Delete(id) // 不存在则直接删 DB
	}

	// 先删除关联记录
	if err := s.recordRepo.DeleteByZoneID(id); err != nil {
		return err
	}
	if err := s.zoneRepo.Delete(id); err != nil {
		return err
	}

	// 清理 named.conf.local 中的配置块
	removeCmd := fmt.Sprintf("sed -i '/^zone \"%s\"/,/^};/d' %s", zone.Name, s.bindConfigPath)
	if _, err := s.ssh.RunCommand(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, removeCmd); err != nil {
		log.Printf("⚠️  named.conf.local 清理失败 (zone=%s): %v", zone.Name, err)
	}
	// rndc reconfig 使配置生效
	if _, err := s.ssh.RunCommand(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, "rndc reconfig"); err != nil {
		log.Printf("⚠️  rndc reload 失败 (zone=%s): %v", zone.Name, err)
	}

	return nil
}

// SyncZoneFile 生成区文件并下发到 Master 服务器
func (s *ZoneService) SyncZoneFile(zoneID uint) error {
	zone, err := s.zoneRepo.GetByID(zoneID)
	if err != nil {
		return fmt.Errorf("获取 Zone 失败: %w", err)
	}

	// Forward Zone 没有区文件
	if zone.ZoneType == "forward" {
		return nil
	}

	records, err := s.recordRepo.ListByZoneID(zoneID, "", nil)
	if err != nil {
		return fmt.Errorf("获取记录失败: %w", err)
	}

	// 生成区文件内容
	content := s.gen.Generate(zone, records)

	// 上传到 Master
	remotePath := fmt.Sprintf("%s/%s", s.zoneDir, getZoneFileName(zone.Name))
	if err := s.bindMgr.UploadZoneFile(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, remotePath, []byte(content)); err != nil {
		return fmt.Errorf("区文件上传失败: %w", err)
	}

	// 语法校验
	valid, output := s.bindMgr.CheckZone(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, zone.Name, remotePath)
	if !valid {
		return fmt.Errorf("区文件语法错误: %s", output)
	}

	return nil
}

// ReloadZone 重新加载 Zone
func (s *ZoneService) ReloadZone(zoneID uint) error {
	zone, err := s.zoneRepo.GetByID(zoneID)
	if err != nil {
		return err
	}

	if zone.ZoneType != "forward" {
		// 普通 Zone：先递增 Serial，再生成区文件
		if err := s.zoneRepo.IncrementSerial(zoneID); err != nil {
			return fmt.Errorf("Serial 递增失败: %w", err)
		}

		zone, err = s.zoneRepo.GetByID(zoneID)
		if err != nil {
			return err
		}

		if err := s.SyncZoneFile(zoneID); err != nil {
			return fmt.Errorf("区文件同步失败: %w", err)
		}
	}

	// reload
	output, err := s.bindMgr.ReloadZone(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, zone.Name)
	if err != nil {
		// Forward Zone 可能尚未在 named.conf 中注册，尝试重新配置
		if zone.ZoneType == "forward" {
			log.Printf("⚠️  Forward Zone reload 失败，尝试重新注册 (zone=%s): %v", zone.Name, err)
			if cfgErr := s.bindMgr.ConfigureForwardZone(
				s.masterHost, s.masterPort, s.masterUser, s.masterPassword,
				zone.Name, zone.Forwarders, zone.ForwardPolicy, s.bindConfigPath,
			); cfgErr != nil {
				return fmt.Errorf("reload 失败且重新注册也失败: %s; %w", output, cfgErr)
			}
			// 重新注册后再次 reload
			output, err = s.bindMgr.ReloadZone(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, zone.Name)
			if err != nil {
				return fmt.Errorf("重新注册后 reload 仍失败: %s, %w", output, err)
			}
			return nil
		}
		return fmt.Errorf("reload 失败: %s, %w", output, err)
	}

	return nil
}

// CheckZoneHealth 检查 Zone 在各服务器上的一致性
func (s *ZoneService) CheckZoneHealth(zoneID uint) (map[string]string, error) {
	zone, err := s.zoneRepo.GetByID(zoneID)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)

	// 检查 Master
	masterSerial, err := s.bindMgr.GetSerial(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, zone.Name)
	if err != nil {
		result["master"] = fmt.Sprintf("error: %v", err)
	} else {
		result["master"] = masterSerial
	}

	return result, nil
}

// syncRecordChanges 记录变更后自动同步区文件并 reload（失败不影响主流程）
func (s *ZoneService) syncRecordChanges(zoneID uint) {
	zone, err := s.zoneRepo.GetByID(zoneID)
	if err != nil || zone.ZoneType == "forward" {
		return
	}
	if err := s.SyncZoneFile(zoneID); err != nil {
		log.Printf("⚠️  记录变更后区文件同步失败 (zone=%s): %v", zone.Name, err)
		return
	}
	if _, err := s.bindMgr.ReloadZone(s.masterHost, s.masterPort, s.masterUser, s.masterPassword, zone.Name); err != nil {
		log.Printf("⚠️  记录变更后 reload 失败 (zone=%s): %v", zone.Name, err)
	}
}

// AddRecord 添加 DNS 记录（自动同步区文件）
func (s *ZoneService) AddRecord(record *model.Record) error {
	if err := s.validateRecord(record); err != nil {
		return err
	}
	if err := s.recordRepo.Create(record); err != nil {
		return err
	}
	s.syncRecordChanges(record.ZoneID)
	return nil
}

// UpdateRecord 更新 DNS 记录（自动同步区文件）
func (s *ZoneService) UpdateRecord(record *model.Record) error {
	if err := s.validateRecord(record); err != nil {
		return err
	}
	if err := s.recordRepo.Update(record); err != nil {
		return err
	}
	s.syncRecordChanges(record.ZoneID)
	return nil
}

// DeleteRecord 删除 DNS 记录（自动同步区文件）
func (s *ZoneService) DeleteRecord(id uint) error {
	// 先查询记录拿到 ZoneID
	record, err := s.recordRepo.GetByID(id)
	if err != nil {
		return s.recordRepo.Delete(id)
	}
	if err := s.recordRepo.Delete(id); err != nil {
		return err
	}
	s.syncRecordChanges(record.ZoneID)
	return nil
}

// ListRecords 获取 Zone 下的记录
func (s *ZoneService) ListRecords(zoneID uint, recordType string) ([]model.Record, error) {
	return s.recordRepo.ListByZoneID(zoneID, recordType, nil)
}

func getZoneFileName(zoneName string) string {
	return fmt.Sprintf("db.%s", zoneName)
}
