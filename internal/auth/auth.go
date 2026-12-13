package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// 令牌类型。
const (
	TokenTypeAccess  = "access"  // 短时访问令牌
	TokenTypeRefresh = "refresh" // 长时刷新令牌（不放进 JWT，落库哈希）
)

// DefaultAccessTTL access token 默认有效期（15 分钟）。
const DefaultAccessTTL = 15 * time.Minute

// DefaultRefreshTTL refresh token 默认有效期（7 天）。
const DefaultRefreshTTL = 7 * 24 * time.Hour

// Claims 是 JWT 里携带的自定义信息。
type Claims struct {
	UserID uint `json:"uid"`
	// Ver 是签发时用户 token_version 快照；登出/改密会递增版本号，
	// 旧 access token 因版本不匹配而失效。
	Ver uint `json:"ver"`
	Typ string `json:"typ"`
	jwt.RegisteredClaims
}

// HashPassword 对明文密码做 bcrypt 哈希。永远不存明文密码。
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword 校验明文密码是否与哈希匹配。
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateAccessToken 为指定用户签发 access token（短时）。
func GenerateAccessToken(secret string, userID, ver uint, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Ver:    ver,
		Typ:    TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        randomID(),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// GenerateRefreshToken 生成随机 refresh token 明文（长度 64 hex）。
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken 对 refresh token 明文做 SHA-256，落库只存哈希。
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ParseToken 校验并解析 JWT，返回其中的 claims。
func ParseToken(secret, tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("无效的令牌")
	}
	return claims, nil
}

// randomID 生成一次性随机标识（jti）。
func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
