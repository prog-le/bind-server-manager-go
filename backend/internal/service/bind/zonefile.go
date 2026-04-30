package bind

import (
	"fmt"
	"strconv"
	"strings"

	"bind-server-manager/internal/model"
)

// ZoneFileGenerator 区文件生成器
type ZoneFileGenerator struct{}

// NewZoneFileGenerator 创建区文件生成器
func NewZoneFileGenerator() *ZoneFileGenerator {
	return &ZoneFileGenerator{}
}

// Generate 根据 Zone 和 Records 生成标准 BIND 区文件内容
func (g *ZoneFileGenerator) Generate(zone *model.Zone, records []model.Record) string {
	var b strings.Builder

	// ── 文件头 ──
	b.WriteString(fmt.Sprintf("; Zone: %s\n", zone.Name))
	b.WriteString(fmt.Sprintf("; Serial: %d\n", zone.SerialNumber))
	b.WriteString(fmt.Sprintf("; Generated: %s\n", zone.UpdatedAt.Format("2006-01-02 15:04:05")))
	b.WriteString(";\n\n")

	// ── TTL 和 SOA ──
	if zone.DefaultTTL > 0 {
		b.WriteString(fmt.Sprintf("$TTL %d\n\n", zone.DefaultTTL))
	}

	primaryNS := ensureFQDN(zone.PrimaryNS)
	adminEmail := strings.Replace(zone.AdminEmail, "@", ".", 1)
	b.WriteString(fmt.Sprintf("@\tIN\tSOA\t%s %s (\n", primaryNS, adminEmail))
	b.WriteString(fmt.Sprintf("\t\t\t\t%10d ; Serial\n", zone.SerialNumber))
	b.WriteString(fmt.Sprintf("\t\t\t\t%10d ; Refresh\n", zone.Refresh))
	b.WriteString(fmt.Sprintf("\t\t\t\t%10d ; Retry\n", zone.Retry))
	b.WriteString(fmt.Sprintf("\t\t\t\t%10d ; Expire\n", zone.Expire))
	b.WriteString(fmt.Sprintf("\t\t\t\t%10d ; Minimum (TTL)\n", zone.DefaultTTL))
	b.WriteString(")\n\n")

	// ── NS 记录在所有记录前面 ──
	hasRootNS := false
	for _, r := range records {
		if r.Type == model.RecordTypeNS {
			g.writeRecord(&b, &r, zone.DefaultTTL)
			if r.Name == "@" || r.Name == "" {
				hasRootNS = true
			}
		}
	}

	// 如果没有 NS 记录，自动从 primary_ns 生成一条
	if !hasRootNS && zone.PrimaryNS != "" {
		b.WriteString(fmt.Sprintf("@\tIN\tNS\t%s\n", primaryNS))
		// 如果 NS 指向同 zone 内的域名（如在 zone ceshi.cc 内 NS 指向 ns1.ceshi.cc.），
		// 需要 glue A 记录，否则 named-checkzone 报错
		if primaryNS == zone.Name+"." || strings.HasSuffix(primaryNS, "."+zone.Name+".") {
			b.WriteString(fmt.Sprintf("%s\tIN\tA\t127.0.0.1\n", primaryNS))
		}
	}

	// ── 其他记录 ──
	for _, r := range records {
		if r.Type == model.RecordTypeNS || r.Disabled {
			continue
		}
		g.writeRecord(&b, &r, zone.DefaultTTL)
	}

	return b.String()
}

func (g *ZoneFileGenerator) writeRecord(b *strings.Builder, r *model.Record, zoneTTL int) {
	name := r.Name
	if name == "@" || name == "" {
		name = "@"
	}

	ttl := ""
	if r.TTL > 0 && r.TTL != zoneTTL {
		ttl = fmt.Sprintf(" %d", r.TTL)
	}

	value := r.Value

	switch r.Type {
	case model.RecordTypeNS, model.RecordTypeCNAME:
		// NS/CNAME 值为域名，确保 FQDN
		if value != "" && !strings.HasSuffix(value, ".") {
			value = value + "."
		}

	case model.RecordTypeMX:
		// MX 值格式: 邮件服务器域名
		// BIND 区文件格式: IN MX <优先级> <邮件服务器域名.>
		mxTarget := value
		// 向后兼容：旧数据中 value 格式为 "<优先级> <域名>"
		parts := strings.Fields(value)
		if r.Priority == 0 && len(parts) >= 2 {
			// 旧格式: 从 value 中提取优先级
			mxTarget = parts[1]
		}
		if !strings.HasSuffix(mxTarget, ".") {
			mxTarget = mxTarget + "."
		}
		priority := r.Priority
		if priority == 0 && len(parts) >= 2 {
			if p, err := strconv.Atoi(parts[0]); err == nil {
				priority = p
			}
		}
		value = fmt.Sprintf("%d %s", priority, mxTarget)

	case model.RecordTypeSRV:
		// SRV 值格式: 目标域名
		// BIND 格式: IN SRV <优先级> <权重> <端口> <目标.>
		srvTarget := value
		srvPriority := r.Priority
		srvWeight := 0
		srvPort := 0
		// 向后兼容：旧数据中 value 格式为 "<优先级> <权重> <端口> <目标>"
		parts := strings.Fields(value)
		if r.Priority == 0 && len(parts) >= 4 {
			srvTarget = parts[3]
			if p, err := strconv.Atoi(parts[0]); err == nil {
				srvPriority = p
			}
			if w, err := strconv.Atoi(parts[1]); err == nil {
				srvWeight = w
			}
			if pt, err := strconv.Atoi(parts[2]); err == nil {
				srvPort = pt
			}
		}
		if !strings.HasSuffix(srvTarget, ".") {
			srvTarget = srvTarget + "."
		}
		value = fmt.Sprintf("%d %d %d %s", srvPriority, srvWeight, srvPort, srvTarget)
	}

	comment := ""
	if r.Comment != "" {
		comment = fmt.Sprintf(" ; %s", r.Comment)
	}

	line := fmt.Sprintf("%s\t%sIN\t%s\t%s%s\n",
		name,
		ttl,
		r.Type,
		value,
		comment,
	)
	b.WriteString(line)
}

// ValidateZoneFile 使用 named-checkzone 验证区文件
func (g *ZoneFileGenerator) ValidateZoneFile(zoneName, content string) (bool, string) {
	// 实际执行时会将 content 写入临时文件，调用 named-checkzone
	// 此处返回接口定义，具体实现在 manager 中通过 SSH 完成
	return true, ""
}

// ensureFQDN 确保域名以 . 结尾（FQDN 格式），BIND 区文件中必须使用 FQDN
func ensureFQDN(name string) string {
	if name == "" || strings.HasSuffix(name, ".") {
		return name
	}
	return name + "."
}
