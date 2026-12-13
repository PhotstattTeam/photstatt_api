package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"consiliumous-backend/internal/middleware"
	"consiliumous-backend/internal/service"
)

// Register 注册并自动登录，返回令牌对与用户信息。
//
//	@Summary		用户注册
//	@Tags			认证
//	@Accept			json
//	@Produce		json
//	@Param			body	body		service.RegisterInput	true	"注册信息"
//	@Success		201		{object}	gin.H
//	@Failure		400		{object}	gin.H
//	@Router			/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var in service.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, pair, err := h.Auth.Register(in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, tokenResponse(pair, u))
}

// Login 登录，返回令牌对与用户信息。
//
//	@Summary		用户登录
//	@Tags			认证
//	@Accept			json
//	@Produce		json
//	@Param			body	body		service.LoginInput	true	"登录信息"
//	@Success		200		{object}	gin.H
//	@Failure		400		{object}	gin.H
//	@Router			/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var in service.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, pair, err := h.Auth.Login(in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, tokenResponse(pair, u))
}

// Refresh 用 refresh token 换取新的令牌对（旧 refresh token 随即吊销）。
//
//	@Summary		刷新令牌
//	@Tags			认证
//	@Accept			json
//	@Produce		json
//	@Param			body	body		object{refresh_token=string}	true	"刷新令牌"
//	@Success		200		{object}	gin.H
//	@Failure		400		{object}	gin.H
//	@Router			/auth/refresh [post]
func (h *Handler) Refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, pair, err := h.Auth.Refresh(in.RefreshToken)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, tokenResponse(pair, u))
}

// Logout 登出：使当前用户所有 access token 失效，并吊销提供的 refresh token。
//
//	@Summary		登出
//	@Tags			认证
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		object{refresh_token=string}	false	"刷新令牌（可选）"
//	@Success		200		{object}	gin.H
//	@Failure		401		{object}	gin.H
//	@Router			/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&in) // refresh token 可选，绑定失败也继续
	if err := h.Auth.Logout(middleware.CurrentUserID(c), in.RefreshToken); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已登出"})
}

// Me 返回当前登录用户信息。
//
//	@Summary		当前用户
//	@Tags			认证
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Failure		401	{object}	gin.H
//	@Router			/me [get]
func (h *Handler) Me(c *gin.Context) {
	u, err := h.Auth.GetByID(middleware.CurrentUserID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// SearchUsers 按姓名或邮箱搜索用户（供管理员加入项目）。
//
//	@Summary		搜索用户
//	@Tags			认证
//	@Produce		json
//	@Security		BearerAuth
//	@Param			q	query		string	true	"姓名或邮箱关键词"
//	@Success		200	{array}		gin.H
//	@Failure		401	{object}	gin.H
//	@Router			/users/search [get]
func (h *Handler) SearchUsers(c *gin.Context) {
	users, err := h.Auth.Search(c.Query("q"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// tokenResponse 统一令牌对 + 用户的响应结构。
func tokenResponse(pair service.TokenPair, u any) gin.H {
	return gin.H{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"user":          u,
	}
}
