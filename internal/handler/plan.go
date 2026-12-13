package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"consiliumous-backend/internal/middleware"
	"consiliumous-backend/internal/service"
)

// CreatePlan 直接新建项目计划（不经过 Issue）。
//	@Summary		创建计划
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans [post]
func (h *Handler) CreatePlan(c *gin.Context) {
	pid, ok := parsePathID(c, "id")
	if !ok {
		return
	}
	var in service.CreatePlanInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Plan.CreateDirect(middleware.CurrentUserID(c), pid, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

// Schedule 勾选 Issue 批量排期。
//	@Summary		批量排期
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/schedule [post]
func (h *Handler) Schedule(c *gin.Context) {
	pid, ok := parsePathID(c, "id")
	if !ok {
		return
	}
	var in service.ScheduleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plans, err := h.Plan.ScheduleFromIssues(middleware.CurrentUserID(c), pid, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, plans)
}

// ListPlans 列出项目计划。
//	@Summary		计划列表
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans [get]
func (h *Handler) ListPlans(c *gin.Context) {
	pid, ok := parsePathID(c, "id")
	if !ok {
		return
	}
	var f service.PlanFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plans, err := h.Plan.List(pid, middleware.CurrentUserID(c), f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, plans)
}

// GetPlan 查看单个计划。
//	@Summary		计划详情
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId [get]
func (h *Handler) GetPlan(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	p, err := h.Plan.Get(pid, planID, middleware.CurrentUserID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// UpdatePlan 编辑计划。
//	@Summary		修改计划
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId [put]
func (h *Handler) UpdatePlan(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	var in service.UpdatePlanInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Plan.Update(middleware.CurrentUserID(c), pid, planID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// AssignPlanOwner 分配/变更负责人。
//	@Summary		修改计划负责人
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId/owner [put]
func (h *Handler) AssignPlanOwner(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	var in service.AssignOwnerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Plan.AssignOwner(middleware.CurrentUserID(c), pid, planID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// LinkPlanIssue 把计划改挂到另一个 Issue。
//	@Summary		关联 Issue
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId/issue [put]
func (h *Handler) LinkPlanIssue(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	var in service.LinkIssueInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Plan.LinkIssue(middleware.CurrentUserID(c), pid, planID, in.IssueID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// UnlinkPlanIssue 解除计划与 Issue 的关联。
//	@Summary		解除 Issue 关联
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId/issue [delete]
func (h *Handler) UnlinkPlanIssue(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	p, err := h.Plan.UnlinkIssue(middleware.CurrentUserID(c), pid, planID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// UpdatePlanState 负责人更新计划状态与进度。
//	@Summary		修改计划状态与进度
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId/state [patch]
func (h *Handler) UpdatePlanState(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	var in service.PlanStateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Plan.UpdateState(middleware.CurrentUserID(c), pid, planID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// CancelPlan 取消计划。
//	@Summary		取消计划
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId/cancel [post]
func (h *Handler) CancelPlan(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	p, err := h.Plan.Cancel(middleware.CurrentUserID(c), pid, planID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// DeletePlan 删除计划。
//	@Summary		删除计划
//	@Tags			计划
//	@Security		BearerAuth
//	@Success		200	{object}	gin.H
//	@Router			/projects/:id/plans/:planId [delete]
func (h *Handler) DeletePlan(c *gin.Context) {
	pid, ok1 := parsePathID(c, "id")
	planID, ok2 := parsePathID(c, "planId")
	if !ok1 || !ok2 {
		return
	}
	if err := h.Plan.Delete(middleware.CurrentUserID(c), pid, planID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
