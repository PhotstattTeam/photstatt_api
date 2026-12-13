package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"consiliumous-backend/internal/config"
	"consiliumous-backend/internal/model"
)

// Open 建立数据库连接。按 cfg.DBDriver 选择驱动：
//
//	sqlite   —— 本地开发默认，单文件零安装
//	postgres —— 部署环境，使用 cfg.DBDSN 连接
func Open(cfg *config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}

	switch cfg.DBDriver {
	case "postgres":
		return gorm.Open(postgres.Open(cfg.DBDSN), gormCfg)
	case "sqlite":
		return gorm.Open(sqlite.Open(cfg.DBPath), gormCfg)
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %q（支持 sqlite / postgres）", cfg.DBDriver)
	}
}

// Migrate 根据 model 中的结构体自动建表（首次运行 / 结构变更时）。
// 需要跨数据库一致的版本化迁移见 migrations.go。
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Project{},
		&model.SubProject{},
		&model.ProjectMember{},
		&model.Issue{},
		&model.Plan{},
		&model.Task{},
		&model.PlanGroup{},
		&model.AuditLog{},
		&model.Comment{},
		&model.UserPreference{},
		&model.RefreshToken{},
		&model.Role{},
		&model.RolePermission{},
	)
}
