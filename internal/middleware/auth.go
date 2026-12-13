package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"consiliumous-backend/internal/auth"
	"consiliumous-backend/internal/model"
)

// contextUserID 是存入 gin.Context 的键，用于在下游取当前登录用户 ID。
const contextUserID = "user_id"

// Auth 解析 Authorization: Bearer <token>，校验类型与 token 版本后把用户 ID 放进上下文。
// 挂在需要登录的路由组上。
func Auth(db *gorm.DB, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "缺少令牌"})
			return
		}
		claims, err := auth.ParseToken(secret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效或已过期"})
			return
		}
		if claims.Typ != auth.TokenTypeAccess {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌类型错误"})
			return
		}

		// 校验 token_version：登出/改密后版本 +1，旧 access token 立即失效。
		var u model.User
		if err := db.Select("token_version").First(&u, claims.UserID).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		if u.TokenVersion != claims.Ver {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌已失效，请重新登录"})
			return
		}

		c.Set(contextUserID, claims.UserID)
		c.Next()
	}
}

// CurrentUserID 从上下文取出当前登录用户 ID。
func CurrentUserID(c *gin.Context) uint {
	v, _ := c.Get(contextUserID)
	id, _ := v.(uint)
	return id
}
