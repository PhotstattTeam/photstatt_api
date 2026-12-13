package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"consiliumous-backend/internal/middleware"
	"consiliumous-backend/internal/service"
)

// ---- 个人计划 ----

//	@Summary		我的个人计划
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans [get]
func (h *Handler) ListMyPlans(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	var f service.PersonalPlanFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plans, err := h.Personal.List(me, me, f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, plans)
}

//	@Summary		创建个人计划
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans [post]
func (h *Handler) CreateMyPlan(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	var in service.CreatePersonalPlanInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Personal.Create(me, me, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

//	@Summary		个人计划详情
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans/:planId [get]
func (h *Handler) GetMyPlan(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	planID, ok := parsePathID(c, "planId")
	if !ok {
		return
	}
	p, err := h.Personal.Get(me, me, planID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

//	@Summary		修改个人计划
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans/:planId [put]
func (h *Handler) UpdateMyPlan(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	planID, ok := parsePathID(c, "planId")
	if !ok {
		return
	}
	var in service.UpdatePersonalPlanInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Personal.Update(me, me, planID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

//	@Summary		删除个人计划
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans/:planId [delete]
func (h *Handler) DeleteMyPlan(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	planID, ok := parsePathID(c, "planId")
	if !ok {
		return
	}
	if err := h.Personal.Delete(me, me, planID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

//	@Summary		修改个人计划状态与进度
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plans/:planId/state [patch]
func (h *Handler) UpdateMyPlanState(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	planID, ok := parsePathID(c, "planId")
	if !ok {
		return
	}
	var in service.PersonalPlanStateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Personal.UpdateState(me, me, planID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// ListMyAssignedPlans 虚拟"项目计划组"：分配给我的项目计划。
//	@Summary		分配给我的项目计划
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/assigned-plans [get]
func (h *Handler) ListMyAssignedPlans(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	rows, err := h.Personal.ListAssigned(me)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, rows)
}

// ---- 个人计划组 ----

//	@Summary		计划组列表
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plan-groups [get]
func (h *Handler) ListMyPlanGroups(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	groups, err := h.Personal.ListGroups(me, me)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, groups)
}

//	@Summary		创建计划组
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plan-groups [post]
func (h *Handler) CreateMyPlanGroup(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	var in service.PlanGroupInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g, err := h.Personal.CreateGroup(me, me, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, g)
}

//	@Summary		修改计划组
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plan-groups/:groupId [put]
func (h *Handler) UpdateMyPlanGroup(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	groupID, ok := parsePathID(c, "groupId")
	if !ok {
		return
	}
	var in service.PlanGroupInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g, err := h.Personal.UpdateGroup(me, me, groupID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, g)
}

//	@Summary		删除计划组
//	@Tags			个人计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/me/plan-groups/:groupId [delete]
func (h *Handler) DeleteMyPlanGroup(c *gin.Context) {
	me := middleware.CurrentUserID(c)
	groupID, ok := parsePathID(c, "groupId")
	if !ok {
		return
	}
	if err := h.Personal.DeleteGroup(me, me, groupID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
