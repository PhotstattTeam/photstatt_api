package service

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"consiliumous-backend/internal/database"
)

// newTestDB 用临时文件建 SQLite 测试库，跑建表 + 迁移（含内置角色种子）。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}
