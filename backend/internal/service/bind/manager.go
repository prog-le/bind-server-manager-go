package bind

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHClient SSH 连接客户端接口
type SSHClient interface {
	RunCommand(host string, port int, user, password, cmd string) (string, error)
	UploadFile(host string, port int, user, password, remotePath string, content []byte) error
	DownloadFile(host string, port int, user, password, remotePath string) ([]byte, error)
}

// RealSSHClient 真实的 SSH 客户端
type RealSSHClient struct {
	timeout time.Duration
}

// NewSSHClient 创建 SSH 客户端
func NewSSHClient(timeout time.Duration) *RealSSHClient {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &RealSSHClient{timeout: timeout}
}

func (c *RealSSHClient) dial(host string, port int, user, password string) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 开发环境跳过主机密钥验证
		Timeout:         c.timeout,
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	return ssh.Dial("tcp", addr, config)
}

// RunCommand 在远程服务器上执行命令
func (c *RealSSHClient) RunCommand(host string, port int, user, password, cmd string) (string, error) {
	client, err := c.dial(host, port, user, password)
	if err != nil {
		return "", fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("SSH session 创建失败: %w", err)
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	if err := session.Run(cmd); err != nil {
		msg := stderr.String()
		if msg == "" {
			msg = stdout.String()
		}
		return "", fmt.Errorf("命令执行失败: %w, output: %s", err, msg)
	}

	return stdout.String(), nil
}

// UploadFile 上传文件到远程服务器
func (c *RealSSHClient) UploadFile(host string, port int, user, password, remotePath string, content []byte) error {
	client, err := c.dial(host, port, user, password)
	if err != nil {
		return fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("SSH session 创建失败: %w", err)
	}
	defer session.Close()

	cmd := fmt.Sprintf("cat > %s", remotePath)
	session.Stdin = bytes.NewReader(content)

	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("文件上传失败: %w", err)
	}
	return nil
}

// DownloadFile 从远程服务器下载文件
func (c *RealSSHClient) DownloadFile(host string, port int, user, password, remotePath string) ([]byte, error) {
	client, err := c.dial(host, port, user, password)
	if err != nil {
		return nil, fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("SSH session 创建失败: %w", err)
	}
	defer session.Close()

	var buf bytes.Buffer
	session.Stdout = &buf

	if err := session.Run(fmt.Sprintf("cat %s", remotePath)); err != nil {
		return nil, fmt.Errorf("文件下载失败: %w", err)
	}

	return buf.Bytes(), nil
}

// ── BIND Manager ─────────────────────────────────────

// BINDManager BIND 服务管理器
type BINDManager struct {
	ssh SSHClient
}

// NewBINDManager 创建 BIND 管理器
func NewBINDManager(ssh SSHClient) *BINDManager {
	return &BINDManager{ssh: ssh}
}

// ConfigureForwardZone 在 BIND 中注册 Forward Zone（已存在则替换）
func (m *BINDManager) ConfigureForwardZone(host string, port int, user, password, zoneName, forwarders, policy, configPath string) error {
	// 先移除旧的配置块（如果存在），确保每次写入的都是最新配置
	removeCmd := fmt.Sprintf("sed -i '/^zone \"%s\"/,/^};/d' %s", zoneName, configPath)
	m.ssh.RunCommand(host, port, user, password, removeCmd) // 忽略错误，不存在也不影响

	// 格式化 forwarders 列表
	forwarderIPs := ""
	if forwarders != "" {
		ips := strings.Split(forwarders, ",")
		for i, ip := range ips {
			ips[i] = strings.TrimSpace(ip)
		}
		forwarderIPs = "\n        forwarders { " + strings.Join(ips, "; ") + "; };"
	}

	zoneBlock := fmt.Sprintf(`
zone "%s" {
    type forward;
    forward %s;%s
};
`, zoneName, policy, forwarderIPs)

	appendCmd := fmt.Sprintf("cat >> %s << 'ZONE_EOF'\n%s\nZONE_EOF", configPath, zoneBlock)
	if _, err := m.ssh.RunCommand(host, port, user, password, appendCmd); err != nil {
		return fmt.Errorf("追加 zone 声明失败: %w", err)
	}

	if _, err := m.ssh.RunCommand(host, port, user, password, "rndc reconfig"); err != nil {
		return fmt.Errorf("rndc reconfig 失败: %w", err)
	}

	return nil
}

// ConfigureZone 在 BIND 中注册新 Zone（已存在则替换）
func (m *BINDManager) ConfigureZone(host string, port int, user, password, zoneName, zoneFilePath, configPath string) error {
	// 先移除旧的配置块（如果存在），确保每次写入的都是最新配置
	removeCmd := fmt.Sprintf("sed -i '/^zone \"%s\"/,/^};/d' %s", zoneName, configPath)
	m.ssh.RunCommand(host, port, user, password, removeCmd) // 忽略错误，不存在也不影响

	// 追加 zone 声明
	zoneBlock := fmt.Sprintf(`
zone "%s" {
    type master;
    file "%s";
    allow-transfer { 172.20.0.3; };
    also-notify { 172.20.0.3; };
};
`, zoneName, zoneFilePath)

	appendCmd := fmt.Sprintf("cat >> %s << 'ZONE_EOF'\n%s\nZONE_EOF", configPath, zoneBlock)
	if _, err := m.ssh.RunCommand(host, port, user, password, appendCmd); err != nil {
		return fmt.Errorf("追加 zone 声明失败: %w", err)
	}

	// rndc reconfig 让 BIND 加载新配置
	if _, err := m.ssh.RunCommand(host, port, user, password, "rndc reconfig"); err != nil {
		return fmt.Errorf("rndc reconfig 失败: %w", err)
	}

	return nil
}

// ReloadZone 重新加载指定 Zone
func (m *BINDManager) ReloadZone(host string, port int, user, password, zoneName string) (string, error) {
	return m.ssh.RunCommand(host, port, user, password, fmt.Sprintf("rndc reload %s", zoneName))
}

// ReloadAll 重新加载所有 Zone
func (m *BINDManager) ReloadAll(host string, port int, user, password string) (string, error) {
	return m.ssh.RunCommand(host, port, user, password, "rndc reload")
}

// SyncZone 触发 Zone 同步（NOTIFY）
func (m *BINDManager) SyncZone(host string, port int, user, password, zoneName string) (string, error) {
	return m.ssh.RunCommand(host, port, user, password, fmt.Sprintf("rndc notify %s", zoneName))
}

// CheckZone 校验 Zone 文件语法
func (m *BINDManager) CheckZone(host string, port int, user, password, zoneName, zoneFilePath string) (bool, string) {
	output, err := m.ssh.RunCommand(host, port, user, password,
		fmt.Sprintf("named-checkzone %s %s", zoneName, zoneFilePath))
	if err != nil {
		return false, fmt.Sprintf("执行失败: %v, output: %s", err, output)
	}
	return true, output
}

// GetSerial 获取 Zone 的 Serial 号
func (m *BINDManager) GetSerial(host string, port int, user, password, zoneName string) (string, error) {
	return m.ssh.RunCommand(host, port, user, password,
		fmt.Sprintf("dig @127.0.0.1 +short SOA %s | awk '{print $3}'", zoneName))
}

// GetServerStatus 获取 BIND 服务状态
func (m *BINDManager) GetServerStatus(host string, port int, user, password string) (string, error) {
	return m.ssh.RunCommand(host, port, user, password, "rndc status")
}

// UploadZoneFile 上传 Zone 文件到 DNS 服务器
func (m *BINDManager) UploadZoneFile(host string, port int, user, password, remotePath string, content []byte) error {
	// 先确保目录存在
	_, err := m.ssh.RunCommand(host, port, user, password,
		fmt.Sprintf("mkdir -p %s", remotePath[:len(remotePath)-len(getFileName(remotePath))]))
	if err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	return m.ssh.UploadFile(host, port, user, password, remotePath, content)
}

func getFileName(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}
