package database

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"consiliumous-backend/internal/auth"
	"consiliumous-backend/internal/model"
)

// SeedSystemAdmin 在启动时按环境变量指定系统管理员（PRD 3.2：系统初始化时指定，全局唯一角色）。
// 若该邮箱用户已存在则提升为系统管理员；若不存在且提供了初始密码则自动创建。
func SeedSystemAdmin(db *gorm.DB, email, password string) error {
	if email == "" {
		return nil
	}
	var u model.User
	err := db.Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if password == "" {
			return nil // 用户尚未注册且未提供密码：等其注册后下次启动再提升
		}
		hash, herr := auth.HashPassword(password)
		if herr != nil {
			return herr
		}
		u = model.User{Email: email, Name: email, PasswordHash: hash, IsSystemAdmin: true}
		return db.Create(&u).Error
	}
	if err != nil {
		return err
	}
	if !u.IsSystemAdmin {
		return db.Model(&u).Update("is_system_admin", true).Error
	}
	return nil
}

// SeedDemoData 写入演示数据（仅本地开发，SEED_DEMO=true 时调用）。
// 幂等：账号已存在则跳过创建。
func SeedDemoData(db *gorm.DB) error {
	var u model.User
	err := db.Where("email = ?", "demo@example.com").First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		hash, herr := auth.HashPassword("demo123456")
		if herr != nil {
			return herr
		}
		u = model.User{Email: "demo@example.com", Name: "演示用户", PasswordHash: hash}
		if err := db.Create(&u).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// 已有个人计划组就不重复种。
	var groupCount int64
	if err := db.Model(&model.PlanGroup{}).Where("user_id = ?", u.ID).Count(&groupCount).Error; err != nil {
		return err
	}
	if groupCount > 0 {
		return nil
	}

	group := model.PlanGroup{UserID: u.ID, Name: "日常计划"}
	if err := db.Create(&group).Error; err != nil {
		return err
	}
	now := time.Now()
	plans := []model.Plan{
		{
			PlanGroupID: &group.ID,
			Source:      model.PlanSourcePersonal,
			Title:       "示例：整理本周工作安排",
			StartTime:   now,
			EndTime:     now.Add(48 * time.Hour),
			OwnerID:     u.ID,
			CreatedBy:   u.ID,
		},
		{
			PlanGroupID: &group.ID,
			Source:      model.PlanSourcePersonal,
			Title:       "示例：阅读一篇文章",
			StartTime:   now,
			EndTime:     now.Add(24 * time.Hour),
			OwnerID:     u.ID,
			CreatedBy:   u.ID,
		},
	}
	return db.Create(&plans).Error
}
