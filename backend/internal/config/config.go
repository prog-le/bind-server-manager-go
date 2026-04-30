package config

import (
	"os"
	"strconv"
	"time"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	BIND     BINDConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	Mode         string // debug / release / test
}

type DatabaseConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type BINDConfig struct {
	MasterSSH   SSHConfig
	SlaveSSH    SSHConfig
	ZoneDir     string
	NamedConfPath  string
		NamedConfLocal   string
		RndcPath    string
		CheckZonePath string
}

type SSHConfig struct {
	Host     string
	Port     int
	User     string
	Password string
}

// Load 从环境变量加载配置
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			Mode:         getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			DSN: getEnv("DATABASE_DSN", "host=127.0.0.1 port=5432 user=bindadmin password=bindadmin_pass dbname=bindmanager sslmode=disable TimeZone=Asia/Shanghai"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "127.0.0.1:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "dev-secret-change-in-production"),
			Expiration: getDuration("JWT_EXPIRATION", 24*time.Hour),
		},
		BIND: BINDConfig{
			MasterSSH: SSHConfig{
				Host:     getEnv("BIND_MASTER_HOST", "127.0.0.1"),
				Port:     getEnvInt("BIND_MASTER_SSH_PORT", 2222),
				User:     getEnv("BIND_MASTER_USER", "root"),
				Password: getEnv("BIND_MASTER_PASSWORD", "bindadmin"),
			},
			SlaveSSH: SSHConfig{
				Host:     getEnv("BIND_SLAVE_HOST", "127.0.0.1"),
				Port:     getEnvInt("BIND_SLAVE_SSH_PORT", 2223),
				User:     getEnv("BIND_SLAVE_USER", "root"),
				Password: getEnv("BIND_SLAVE_PASSWORD", "bindadmin"),
			},
			ZoneDir:       getEnv("BIND_ZONE_DIR", "/etc/bind/zones"),
			NamedConfPath: getEnv("BIND_NAMED_CONF", "/etc/bind/named.conf"),
			NamedConfLocal:  getEnv("BIND_NAMED_CONF_LOCAL", "/etc/bind/named.conf.local"),
				RndcPath:      getEnv("BIND_RNDC_PATH", "/usr/sbin/rndc"),
				CheckZonePath: getEnv("BIND_CHECKZONE_PATH", "/usr/sbin/named-checkzone"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
