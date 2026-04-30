package service

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"

	"bind-server-manager/internal/model"
)

// ValidationError 记录校验错误
type ValidationError struct {
	Field   string `json:"field"`   // name / type / value
	Message string `json:"message"` // 错误描述
}

func (e *ValidationError) Error() string {
	return e.Message
}

// ZoneValidationResult Zone 整体一致性检查结果
type ZoneValidationResult struct {
	Passed  bool              `json:"passed"`
	Errors  []ValidationError `json:"errors"`
	Warnings []string         `json:"warnings"`
}

// ── 记录值格式校验 ────────────────────────────────────

func validateRecordValue(recordType model.RecordType, value string) *ValidationError {
	switch recordType {
	case model.RecordTypeA:
		ip := net.ParseIP(value)
		if ip == nil || strings.Contains(value, ":") {
			return &ValidationError{Field: "value", Message: "A 记录值必须是合法的 IPv4 地址"}
		}
		if ip.IsUnspecified() {
			return &ValidationError{Field: "value", Message: "A 记录值不能为 0.0.0.0"}
		}

	case model.RecordTypeAAAA:
		ip := net.ParseIP(value)
		if ip == nil || !strings.Contains(value, ":") {
			return &ValidationError{Field: "value", Message: "AAAA 记录值必须是合法的 IPv6 地址"}
		}

	case model.RecordTypeCNAME:
		if !isValidHostname(value) {
			return &ValidationError{Field: "value", Message: "CNAME 记录值必须是合法域名"}
		}
		if strings.EqualFold(value, ".") {
			return &ValidationError{Field: "value", Message: "CNAME 不能指向根"}
		}

	case model.RecordTypeNS:
		if !isValidHostname(value) {
			return &ValidationError{Field: "value", Message: "NS 记录值必须是合法域名"}
		}

	case model.RecordTypeMX:
		if !isValidHostname(value) {
			return &ValidationError{Field: "value", Message: "MX 邮件服务器地址必须是合法域名（如 mail.example.com）"}
		}

	case model.RecordTypeTXT:
		if len(value) > 255 {
			return &ValidationError{Field: "value", Message: "TXT 记录值不能超过 255 个字符"}
		}

	case model.RecordTypeSRV:
		if !isValidHostname(value) {
			return &ValidationError{Field: "value", Message: "SRV 目标域名必须是合法域名（如 svc.example.com）"}
		}

	case model.RecordTypePTR:
		// 允许 IP 或域名格式
		if !isValidHostname(value) && net.ParseIP(value) == nil {
			return &ValidationError{Field: "value", Message: "PTR 记录值必须是合法域名或 IP 地址"}
		}

	case model.RecordTypeCAA:
		parts := strings.Fields(value)
		if len(parts) < 2 {
			return &ValidationError{Field: "value", Message: "CAA 记录格式: <flags> <tag> <value>"}
		}
		flags, err := strconv.Atoi(parts[0])
		if err != nil || flags < 0 || flags > 255 {
			return &ValidationError{Field: "value", Message: "CAA flags 必须在 0–255 之间"}
		}
		tag := strings.ToLower(parts[1])
		if tag != "issue" && tag != "issuewild" && tag != "iodef" {
			return &ValidationError{Field: "value", Message: "CAA tag 必须是 issue / issuewild / iodef"}
		}
	}
	return nil
}

// ── 域名合法性校验 ────────────────────────────────────

var hostnameRegex = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9\-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9\-]{0,61}[a-z0-9])?)*\.?$`)

func isValidHostname(name string) bool {
	if len(name) < 1 || len(name) > 253 {
		return false
	}
	return hostnameRegex.MatchString(name)
}

// validateNameLength 校验记录名称的标签长度（RFC 1035 §2.3.4）
func validateNameLength(name string) *ValidationError {
	if name == "@" || name == "" {
		return nil // zone root 特殊标记
	}
	labels := strings.Split(name, ".")
	for i, label := range labels {
		if len(label) > 63 {
			return &ValidationError{
				Field:   "name",
				Message: fmt.Sprintf("域名标签 #%d 超过 63 个字符（当前 %d 个）", i+1, len(label)),
			}
		}
	}
	if len(name) > 253 {
		return &ValidationError{
			Field:   "name",
			Message: fmt.Sprintf("域名总长度超过 253 个字符（当前 %d 个）", len(name)),
		}
	}
	return nil
}

// ── 冲突检测 ──────────────────────────────────────────

// checkRecordConflict 检查新增/更新的记录是否与已有记录冲突
func checkRecordConflict(r *model.Record, existing []model.Record) *ValidationError {
	for _, e := range existing {
		if e.ID == r.ID {
			continue // 更新场景排除自身
		}
		if e.Name != r.Name {
			continue
		}

		// 1) CNAME 不能与任何其他记录共存（RFC 2181 §10.1）
		if r.Type == model.RecordTypeCNAME || e.Type == model.RecordTypeCNAME {
			return &ValidationError{
				Field:   "type",
				Message: fmt.Sprintf("CNAME 记录不能与其他记录共存（%s 已存在 %s 记录）", r.Name, e.Type),
			}
		}
	}

	return nil
}

// checkDuplicateRecord 检查完全重复的记录
func checkDuplicateRecord(r *model.Record, existing []model.Record) *ValidationError {
	for _, e := range existing {
		if e.ID == r.ID {
			continue
		}
		if e.Name == r.Name && e.Type == r.Type && e.Value == r.Value {
			return &ValidationError{
				Field:   "value",
				Message: fmt.Sprintf("完全相同的记录已存在（%s %s %s）", e.Name, e.Type, e.Value),
			}
		}
	}
	return nil
}

// ── Zone 全局校验 ─────────────────────────────────────

// ValidateZone 对 Zone 做全量一致性检查
func (s *ZoneService) ValidateZone(zoneID uint) (*ZoneValidationResult, error) {
	zone, err := s.zoneRepo.GetByID(zoneID)
	if err != nil {
		return nil, fmt.Errorf("获取 Zone 失败: %w", err)
	}

	records, err := s.recordRepo.ListByZoneID(zoneID, "", nil)
	if err != nil {
		return nil, fmt.Errorf("获取记录失败: %w", err)
	}

	result := &ZoneValidationResult{
		Passed:   true,
		Errors:   []ValidationError{},
		Warnings: []string{},
	}

	// ── 1. 检查 SOA 必填字段 ──
	if zone.PrimaryNS == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field: "primary_ns", Message: "Zone 缺少主名称服务器（Primary NS）",
		})
	}
	if zone.AdminEmail == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field: "admin_email", Message: "Zone 缺少管理员邮箱（Admin Email）",
		})
	}

	// ── 2. 根 @ 必须至少有一条 NS 记录 ──
	hasRootNS := false
	for _, r := range records {
		if r.Type == model.RecordTypeNS && (r.Name == "@" || r.Name == "") {
			hasRootNS = true
			break
		}
	}
	if !hasRootNS {
		result.Errors = append(result.Errors, ValidationError{
			Field: "records", Message: "Zone 根(@)缺少 NS 记录。将自动使用 Primary NS 补充",
		})
	}

	// ── 3. 全量 CNAME 冲突检测 ──
	nameTypes := make(map[string][]model.RecordType)
	for _, r := range records {
		if r.Disabled {
			continue
		}
		nameTypes[r.Name] = append(nameTypes[r.Name], r.Type)
	}
	for name, types := range nameTypes {
		hasCNAME := false
		hasOther := false
		for _, t := range types {
			if t == model.RecordTypeCNAME {
				hasCNAME = true
			} else {
				hasOther = true
			}
		}
		if hasCNAME && hasOther {
			result.Errors = append(result.Errors, ValidationError{
				Field: "records",
				Message: fmt.Sprintf("CNAME 冲突：%s 同时存在 CNAME 和其他类型记录", name),
			})
		}
	}

	// ── 4. 检查 MX/SRV 格式 ──
	for _, r := range records {
		if r.Disabled {
			continue
		}
		err := validateRecordValue(r.Type, r.Value)
		if err != nil {
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("%s %s: %s", r.Name, r.Type, err.Message))
		}
	}

	// ── 5. Serial 检查 ──
	if zone.SerialNumber == 0 {
		result.Warnings = append(result.Warnings, "Serial 号为 0，建议更新")
	}

	if len(result.Errors) > 0 {
		result.Passed = false
	}

	return result, nil
}

// validateRecord 单条记录校验（新增/更新时调用）
func (s *ZoneService) validateRecord(r *model.Record) error {
	// 基本字段
	if r.Name == "" {
		return &ValidationError{Field: "name", Message: "记录名不能为空"}
	}
	if r.Value == "" {
		return &ValidationError{Field: "value", Message: "记录值不能为空"}
	}
	if r.Type == "" {
		return &ValidationError{Field: "type", Message: "记录类型不能为空"}
	}

	// 域名标签长度（RFC 1035 §2.3.4）
	if err := validateNameLength(r.Name); err != nil {
		return err
	}

	// 记录值格式（按类型）
	if err := validateRecordValue(r.Type, r.Value); err != nil {
		return err
	}

	// MX/SRV 必须指定优先级
	if (r.Type == model.RecordTypeMX || r.Type == model.RecordTypeSRV) && r.Priority < 1 {
		return &ValidationError{Field: "priority", Message: "MX/SRV 记录优先级必须 ≥ 1"}
	}

	// 查询已有记录
	existing, err := s.recordRepo.ListByZoneID(r.ZoneID, "", nil)
	if err != nil {
		return fmt.Errorf("查询已有记录失败: %w", err)
	}

	// CNAME 冲突
	if err := checkRecordConflict(r, existing); err != nil {
		return err
	}

	// 重复记录
	if err := checkDuplicateRecord(r, existing); err != nil {
		return err
	}

	return nil
}
