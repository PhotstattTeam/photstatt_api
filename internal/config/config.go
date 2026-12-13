package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config 汇总全部运行时配置。
type Config struct {
	Port   string // 监听端口
	DBDriver string // 数据库驱动：sqlite / postgres
	DBPath   string // SQLite 文件路径
	DBDSN    string // PostgreSQL DSN（仅 postgres 驱动使用）

	JWTSecret      string // JWT 签名密钥
	AccessTokenTTL time.Duration // access token 有效期
	RefreshTokenTTL time.Duration // refresh token 有效期

	CorsAllowedOrigins []string // 跨域白名单

	SystemAdminEmail    string // 系统管理员邮箱（启动时提升）
	SystemAdminPassword string // 系统管理员初始密码（可选，仅首次创建时用）

	SeedDemo bool // 是否写入演示种子数据（仅本地开发用）
}

// Load 从环境变量 / .env 文件读取配置。
func Load() *Config {
	_ = godotenv.Load() // 找不到 .env 也不报错，使用默认值

	return &Config{
		Port:               getenv("PORT", "8081"),
		DBDriver:           strings.ToLower(getenv("DB_DRIVER", "sqlite")),
		DBPath:             getenv("DB_PATH", "consiliumous.db"),
		DBDSN:              getenv("DB_DSN", "host=localhost user=postgres password=postgres dbname=consiliumous port=5432 sslmode=disable"),
		JWTSecret:          getenv("JWT_SECRET", "dev-secret-change-me"),
		AccessTokenTTL:     getenvDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:    getenvDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
		CorsAllowedOrigins: strings.Split(getenv("CORS_ALLOWED_ORIGINS", "*"), ","),
		SystemAdminEmail:    getenv("SYSTEM_ADMIN_EMAIL", ""),
		SystemAdminPassword: getenv("SYSTEM_ADMIN_PASSWORD", ""),
		SeedDemo:            getenvBool("SEED_DEMO", false),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func getenvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
