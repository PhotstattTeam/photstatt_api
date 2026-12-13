package service

import (
	"gorm.io/gorm"

	"consiliumous-backend/internal/model"
)

// 本文件是 RBAC 权限解析层：把「角色 → 权限点」的判定集中在这里。
// 权限点常量见 model.Perm*，内置角色由迁移 0001_seed_builtin_roles 写入。

// rolePermissions 返回某角色拥有的权限点列表。
func rolePermissions(db *gorm.DB, roleName string) ([]string, error) {
	var perms []string
	err := db.Table("role_permissions").
		Select("role_permissions.permission").
		Joins("JOIN roles ON roles.id = role_permissions.role_id").
		Where("roles.name = ?", roleName).
		Pluck("permission", &perms).Error
	return perms, err
}

// projectRoleHasPermission 纯项目角色判定：不包含系统管理员旁路。
func projectRoleHasPermission(db *gorm.DB, projectID, userID uint, perm string) (bool, error) {
	var m model.ProjectMember
	err := db.Where("project_id = ? AND user_id = ?", projectID, userID).First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	perms, err := rolePermissions(db, m.Role)
	if err != nil {
		return false, err
	}
	for _, p := range perms {
		if p == perm || p == model.PermAdminAll {
			return true, nil
		}
	}
	return false, nil
}

// HasProjectPermission 判断用户在某项目是否拥有指定权限（含系统管理员旁路）。
func HasProjectPermission(db *gorm.DB, projectID, userID uint, perm string) (bool, error) {
	if sys, err := IsSystemAdmin(db, userID); err != nil {
		return false, err
	} else if sys {
		return true, nil
	}
	return projectRoleHasPermission(db, projectID, userID, perm)
}

// HasPermission 全局权限判断。当前仅有系统管理员拥有 admin.all。
func HasPermission(db *gorm.DB, userID uint, perm string) (bool, error) {
	sys, err := IsSystemAdmin(db, userID)
	if err != nil {
		return false, err
	}
	if sys {
		return true, nil
	}
	// 未来可在此扩展全局自定义角色。
	return false, nil
}

// UserProjectRole 返回用户在某项目的角色名（非成员返回空串）。
func UserProjectRole(db *gorm.DB, projectID, userID uint) (string, error) {
	var m model.ProjectMember
	err := db.Where("project_id = ? AND user_id = ?", projectID, userID).First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return m.Role, nil
}
