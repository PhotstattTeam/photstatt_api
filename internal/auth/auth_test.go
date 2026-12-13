package auth

import (
	"testing"
	"time"
)

func TestHashAndCheckPassword(t *testing.T) {
	h, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !CheckPassword(h, "secret123") {
		t.Fatal("正确密码应通过校验")
	}
	if CheckPassword(h, "wrong-password") {
		t.Fatal("错误密码不应通过校验")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	tok, err := GenerateAccessToken("test-secret", 42, 3, time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	claims, err := ParseToken("test-secret", tok)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Ver != 3 {
		t.Fatalf("Ver = %d, want 3", claims.Ver)
	}
	if claims.Typ != TokenTypeAccess {
		t.Fatalf("Typ = %q, want %q", claims.Typ, TokenTypeAccess)
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	tok, _ := GenerateAccessToken("secret-a", 1, 0, time.Minute)
	if _, err := ParseToken("secret-b", tok); err == nil {
		t.Fatal("错误密钥应解析失败")
	}
}

func TestAccessTokenExpiry(t *testing.T) {
	tok, err := GenerateAccessToken("s", 1, 0, -time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := ParseToken("s", tok); err == nil {
		t.Fatal("过期 token 应解析失败")
	}
}

func TestRefreshTokenAndHash(t *testing.T) {
	raw, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	if len(raw) != 64 {
		t.Fatalf("refresh token 长度 = %d, want 64", len(raw))
	}
	if HashToken(raw) == raw {
		t.Fatal("哈希不应等于明文")
	}
	if HashToken(raw) != HashToken(raw) {
		t.Fatal("同一明文哈希应稳定")
	}
}
