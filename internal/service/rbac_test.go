package service

import (
	"testing"

	"consiliumous-backend/internal/model"
)

func TestHasProjectPermission(t *testing.T) {
	db := newTestDB(t)

	u := model.User{Email: "u@b.com", Name: "U", PasswordHash: "x"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	p := model.Project{Name: "P", CreatedBy: u.ID, OwnerID: u.ID}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}

	// admin 角色 → 有 project.manage
	if err := db.Create(&model.ProjectMember{ProjectID: p.ID, UserID: u.ID, Role: model.RoleAdmin}).Error; err != nil {
		t.Fatal(err)
	}
	ok, err := HasProjectPermission(db, p.ID, u.ID, model.PermProjectManage)
	if err != nil || !ok {
		t.Fatalf("admin 应有 project.manage: ok=%v err=%v", ok, err)
	}

	// member 角色 → 无 project.manage，但有 issue.comment
	if err := db.Model(&model.ProjectMember{}).Where("project_id = ? AND user_id = ?", p.ID, u.ID).
		Update("role", model.RoleMember).Error; err != nil {
		t.Fatal(err)
	}
	ok, err = HasProjectPermission(db, p.ID, u.ID, model.PermProjectManage)
	if err != nil || ok {
		t.Fatalf("member 不应有 project.manage: ok=%v err=%v", ok, err)
	}
	ok, err = HasProjectPermission(db, p.ID, u.ID, model.PermIssueComment)
	if err != nil || !ok {
		t.Fatalf("member 应有 issue.comment: ok=%v err=%v", ok, err)
	}

	// 非成员 → 无任何权限
	other := model.User{Email: "other@b.com", Name: "O", PasswordHash: "x"}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	ok, err = HasProjectPermission(db, p.ID, other.ID, model.PermIssueComment)
	if err != nil || ok {
		t.Fatalf("非成员不应有权限: ok=%v err=%v", ok, err)
	}
}

func TestSystemAdminBypass(t *testing.T) {
	db := newTestDB(t)

	admin := model.User{Email: "admin@b.com", Name: "A", PasswordHash: "x", IsSystemAdmin: true}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	// 系统管理员即使不是项目成员也拥有全部项目权限
	ok, err := HasProjectPermission(db, 999, admin.ID, model.PermProjectManage)
	if err != nil || !ok {
		t.Fatalf("系统管理员应拥有 project.manage: ok=%v err=%v", ok, err)
	}
}

func TestIsProjectAdminMatchesRole(t *testing.T) {
	db := newTestDB(t)

	u := model.User{Email: "u@b.com", Name: "U", PasswordHash: "x"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	p := model.Project{Name: "P", CreatedBy: u.ID, OwnerID: u.ID}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectMember{ProjectID: p.ID, UserID: u.ID, Role: model.RoleAdmin}).Error; err != nil {
		t.Fatal(err)
	}

	ok, err := IsProjectAdmin(db, p.ID, u.ID)
	if err != nil || !ok {
		t.Fatalf("admin 角色应判定为项目管理员: ok=%v err=%v", ok, err)
	}
}
