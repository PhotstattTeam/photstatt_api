package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"consiliumous-backend/internal/auth"
	"consiliumous-backend/internal/model"
)

// AuthService 处理注册、登录、刷新、登出与当前用户查询。
type AuthService struct {
	DB             *gorm.DB
	JWTSecret      string
	AccessTokenTTL time.Duration
	RefreshTokenTTL time.Duration
}

func NewAuthService(db *gorm.DB, secret string, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{DB: db, JWTSecret: secret, AccessTokenTTL: accessTTL, RefreshTokenTTL: refreshTTL}
}

type RegisterInput struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// TokenPair 登录/刷新返回的一对令牌。
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // access token 有效秒数
}

// Register 创建新用户并自动登录，返回用户与令牌对。邮箱唯一。
func (s *AuthService) Register(in RegisterInput) (*model.User, TokenPair, error) {
	var count int64
	if err := s.DB.Model(&model.User{}).Where("email = ?", in.Email).Count(&count).Error; err != nil {
		return nil, TokenPair{}, err
	}
	if count > 0 {
		return nil, TokenPair{}, errors.New("该邮箱已被注册")
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, TokenPair{}, err
	}
	u := model.User{Email: in.Email, Name: in.Name, PasswordHash: hash}
	if err := s.DB.Create(&u).Error; err != nil {
		return nil, TokenPair{}, err
	}
	pair, err := s.issuePair(&u)
	return &u, pair, err
}

// Login 校验邮箱密码，成功返回用户与令牌对。
func (s *AuthService) Login(in LoginInput) (*model.User, TokenPair, error) {
	var u model.User
	if err := s.DB.Where("email = ?", in.Email).First(&u).Error; err != nil {
		return nil, TokenPair{}, errors.New("邮箱或密码错误")
	}
	if !auth.CheckPassword(u.PasswordHash, in.Password) {
		return nil, TokenPair{}, errors.New("邮箱或密码错误")
	}
	pair, err := s.issuePair(&u)
	return &u, pair, err
}

// Refresh 校验 refresh token 并轮换：吊销旧 token，签发新的一对。
func (s *AuthService) Refresh(raw string) (*model.User, TokenPair, error) {
	hash := auth.HashToken(raw)
	var rt model.RefreshToken
	if err := s.DB.Where("hash = ?", hash).First(&rt).Error; err != nil {
		return nil, TokenPair{}, ErrInvalidRefresh
	}
	if rt.RevokedAt != nil || time.Now().After(rt.ExpiresAt) {
		return nil, TokenPair{}, ErrInvalidRefresh
	}
	now := time.Now()
	if err := s.DB.Model(&rt).Update("revoked_at", &now).Error; err != nil {
		return nil, TokenPair{}, err
	}

	var u model.User
	if err := s.DB.First(&u, rt.UserID).Error; err != nil {
		return nil, TokenPair{}, ErrNotFound
	}
	pair, err := s.issuePair(&u)
	return &u, pair, err
}

// Logout 登出：递增 token_version 使该用户全部 access token 失效，
// 并在提供了 refresh token 时吊销它。
func (s *AuthService) Logout(userID uint, raw string) error {
	if err := s.DB.Model(&model.User{}).Where("id = ?", userID).
		Update("token_version", gorm.Expr("token_version + 1")).Error; err != nil {
		return err
	}
	if raw != "" {
		now := time.Now()
		if err := s.DB.Model(&model.RefreshToken{}).
			Where("hash = ? AND user_id = ?", auth.HashToken(raw), userID).
			Update("revoked_at", &now).Error; err != nil {
			return err
		}
	}
	return nil
}

// issuePair 为用户签发 access + refresh 令牌对，并落库 refresh token 哈希。
func (s *AuthService) issuePair(u *model.User) (TokenPair, error) {
	access, err := auth.GenerateAccessToken(s.JWTSecret, u.ID, u.TokenVersion, s.AccessTokenTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	rt := model.RefreshToken{
		UserID:    u.ID,
		Hash:      auth.HashToken(refresh),
		ExpiresAt: time.Now().Add(s.RefreshTokenTTL),
	}
	if err := s.DB.Create(&rt).Error; err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(s.AccessTokenTTL.Seconds()),
	}, nil
}

// GetByID 按 ID 查用户。
func (s *AuthService) GetByID(id uint) (*model.User, error) {
	var u model.User
	if err := s.DB.First(&u, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &u, nil
}

// Search 按姓名或邮箱模糊搜索用户（US-PROJ-03：管理员搜索用户加入项目）。
func (s *AuthService) Search(q string) ([]model.User, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return []model.User{}, nil
	}
	var users []model.User
	like := "%" + q + "%"
	err := s.DB.Where("name LIKE ? OR email LIKE ?", like, like).Order("id").Limit(20).Find(&users).Error
	return users, err
}
