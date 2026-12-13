package service

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"consiliumous-backend/internal/auth"
	"consiliumous-backend/internal/model"
)

func newAuthSvc(t *testing.T) (*AuthService, *gorm.DB) {
	db := newTestDB(t)
	return NewAuthService(db, "test-secret", time.Minute, time.Hour), db
}

func TestRegisterLoginRefreshLogout(t *testing.T) {
	svc, db := newAuthSvc(t)

	// 注册
	u, pair, err := svc.Register(RegisterInput{Email: "a@b.com", Name: "A", Password: "secret123"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.ID == 0 || pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("注册应返回用户与令牌对")
	}

	// access token 可解析且版本一致
	claims, err := auth.ParseToken("test-secret", pair.AccessToken)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.Ver != u.TokenVersion {
		t.Fatalf("access token ver = %d, 用户版本 = %d", claims.Ver, u.TokenVersion)
	}

	// 刷新：旧 refresh token 轮换
	u2, pair2, err := svc.Refresh(pair.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if u2.ID != u.ID {
		t.Fatal("刷新应返回同一用户")
	}
	if _, _, err := svc.Refresh(pair.RefreshToken); err == nil {
		t.Fatal("轮换后旧 refresh token 应失效")
	}

	// 登出：版本 +1，refresh token 吊销
	if err := svc.Logout(u.ID, pair2.RefreshToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	var fresh model.User
	if err := db.First(&fresh, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if fresh.TokenVersion != u.TokenVersion+1 {
		t.Fatalf("登出后版本应为 %d，实际 %d", u.TokenVersion+1, fresh.TokenVersion)
	}
	if _, _, err := svc.Refresh(pair2.RefreshToken); err == nil {
		t.Fatal("登出后 refresh token 应失效")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, _ := newAuthSvc(t)
	if _, _, err := svc.Register(RegisterInput{Email: "a@b.com", Name: "A", Password: "secret123"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Login(LoginInput{Email: "a@b.com", Password: "wrong"}); err == nil {
		t.Fatal("错误密码应登录失败")
	}
	if _, _, err := svc.Login(LoginInput{Email: "a@b.com", Password: "secret123"}); err != nil {
		t.Fatalf("正确密码应登录成功: %v", err)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc, _ := newAuthSvc(t)
	in := RegisterInput{Email: "dup@b.com", Name: "D", Password: "secret123"}
	if _, _, err := svc.Register(in); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Register(in); err == nil {
		t.Fatal("重复邮箱应注册失败")
	}
}

func TestRefreshInvalidToken(t *testing.T) {
	svc, _ := newAuthSvc(t)
	if _, _, err := svc.Refresh("nonexistent"); err != ErrInvalidRefresh {
		t.Fatalf("无效 refresh token 应返回 ErrInvalidRefresh，实际 %v", err)
	}
}
