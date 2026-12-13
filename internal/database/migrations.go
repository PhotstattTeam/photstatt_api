package database

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"consiliumous-backend/internal/model"
)

// Migration 一次版本化迁移。Version 单调递增、只增不改。
// AutoMigrate 负责结构表；这里承载它覆盖不了的版本化变更：
// 数据回填、索引调整、内置角色/权限等需要「只执行一次」的操作。
type Migration struct {
	Version string
	Up      func(*gorm.DB) error
}

// migrations 按 Version 升序执行，切勿删除/重排已发布的条目。
var migrations = []Migration{
	{Version: "0001_seed_builtin_roles", Up: seedBuiltinRoles},
	{Version: "0002_backfill_token_version", Up: backfillTokenVersion},
}

// schemaMigration 迁移记录表。
type schemaMigration struct {
	Version   string    `gorm:"primaryKey;size:100"`
	AppliedAt time.Time `gorm:"not null"`
}

// RunMigrations 建迁移记录表，并按顺序执行未应用的迁移。
func RunMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(&schemaMigration{}); err != nil {
		return err
	}
	for _, m := range migrations {
		var count int64
		if err := db.Model(&schemaMigration{}).Where("version = ?", m.Version).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		// 每个迁移包在事务里，失败回滚且不记版本。
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := m.Up(tx); err != nil {
				return err
			}
			return tx.Create(&schemaMigration{Version: m.Version, AppliedAt: time.Now()}).Error
		}); err != nil {
			return fmt.Errorf("迁移 %s 失败: %w", m.Version, err)
		}
	}
	return nil
}

// seedBuiltinRoles 写入内置角色与权限（幂等：已存在则跳过）。
func seedBuiltinRoles(db *gorm.DB) error {
	rolePerms := map[string][]string{
		model.RoleSystemAdmin: {
			model.PermAdminAll,
			model.PermProjectManage,
			model.PermIssueManage,
			model.PermIssueComment,
			model.PermPlanManage,
			model.PermPersonalManage,
		},
		model.RoleAdmin: {
			model.PermProjectManage,
			model.PermIssueManage,
			model.PermIssueComment,
			model.PermPlanManage,
		},
		model.RoleMember: {
			model.PermIssueManage,
			model.PermIssueComment,
			model.PermPlanManage,
		},
		model.RoleViewer: {
			model.PermIssueComment,
		},
	}

	for name, perms := range rolePerms {
		role := model.Role{Name: name, Scope: model.RoleScopeProject, Builtin: true}
		if name == model.RoleSystemAdmin {
			role.Scope = model.RoleScopeGlobal
		}
		if err := db.Where(model.Role{Name: name}).FirstOrCreate(&role).Error; err != nil {
			return err
		}
		for _, p := range perms {
			rp := model.RolePermission{RoleID: role.ID, Permission: p}
			if err := db.Where(model.RolePermission{RoleID: role.ID, Permission: p}).
				FirstOrCreate(&rp).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// backfillTokenVersion 为存量用户补 token_version 默认值。
// SQLite/Postgres 均由 AutoMigrate 补列，这里只做数据兜底。
func backfillTokenVersion(db *gorm.DB) error {
	return db.Model(&model.User{}).Where("token_version IS NULL").Update("token_version", 0).Error
}
