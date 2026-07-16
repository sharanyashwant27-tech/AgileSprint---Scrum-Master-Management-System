package handlers

import (
	"net/http"
	"time"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

func (a *API) CreateSprint(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var req struct {
		Name          string `json:"name" binding:"required"`
		Goal          string `json:"goal"`
		DurationDays  int    `json:"duration_days"`
		Capacity      int    `json:"capacity"`
		StartDate     string `json:"start_date"`
		EndDate       string `json:"end_date"`
		TeamMemberIDs []uint `json:"team_member_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	sprint := models.Sprint{
		ProjectID:    projectID,
		Name:         req.Name,
		Goal:         req.Goal,
		DurationDays: req.DurationDays,
		Capacity:     req.Capacity,
	}
	if req.StartDate != "" {
		if t, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			sprint.StartDate = &t
		}
	}
	if req.EndDate != "" {
		if t, err := time.Parse("2006-01-02", req.EndDate); err == nil {
			sprint.EndDate = &t
		}
	}
	if err := a.Svc.CreateSprint(&sprint, req.TeamMemberIDs...); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Members.User").First(&sprint, sprint.ID)
	a.publish(projectID, "sprint.created", sprint)
	c.JSON(http.StatusCreated, sprint)
}

func (a *API) ListSprints(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprints []models.Sprint
	if err := a.DB.Where("project_id = ?", projectID).Preload("Members.User").Order("id desc").Find(&sprints).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sprints)
}

func (a *API) GetSprint(c *gin.Context) {
	id, _ := idParam(c, "sprintID")
	var sprint models.Sprint
	if err := a.DB.Preload("WorkItems.Assignee").Preload("Members.User").First(&sprint, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sprint not found"})
		return
	}
	c.JSON(http.StatusOK, sprint)
}

func (a *API) StartSprint(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "sprintID")
	sprint, err := a.Svc.StartSprint(id, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(sprint.ProjectID, "sprint.started", sprint)
	c.JSON(http.StatusOK, sprint)
}

func (a *API) CompleteSprint(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "sprintID")
	sprint, err := a.Svc.CompleteSprint(id, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(sprint.ProjectID, "sprint.completed", sprint)
	c.JSON(http.StatusOK, sprint)
}

func (a *API) CancelSprint(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "sprintID")
	sprint, err := a.Svc.CancelSprint(id, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(sprint.ProjectID, "sprint.cancelled", sprint)
	c.JSON(http.StatusOK, sprint)
}

func (a *API) SprintBacklog(c *gin.Context) {
	id, _ := idParam(c, "sprintID")
	items, err := a.Svc.SprintBacklog(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (a *API) CreateWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	var req struct {
		Type               models.WorkItemType   `json:"type" binding:"required"`
		Title              string                `json:"title" binding:"required"`
		Description        string                `json:"description"`
		Status             models.WorkItemStatus `json:"status"`
		Priority           models.Priority       `json:"priority"`
		StoryPoints        int                   `json:"story_points"`
		EstimateHours      float64               `json:"estimate_hours"`
		AssigneeID         *uint                 `json:"assignee_id"`
		ParentID           *uint                 `json:"parent_id"`
		SprintID           *uint                 `json:"sprint_id"`
		Labels             string                `json:"labels"`
		AcceptanceCriteria string                `json:"acceptance_criteria"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type and title required"})
		return
	}
	item := models.WorkItem{
		ProjectID: projectID, Type: req.Type, Title: req.Title, Description: req.Description,
		Status: req.Status, Priority: req.Priority, StoryPoints: req.StoryPoints,
		EstimateHours: req.EstimateHours, AssigneeID: req.AssigneeID, ParentID: req.ParentID,
		SprintID: req.SprintID, Labels: req.Labels, AcceptanceCriteria: req.AcceptanceCriteria,
		ReporterID: cl.UserID,
	}
	if err := a.Svc.CreateWorkItem(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Assignee").First(&item, item.ID)
	a.publish(projectID, "work_item.created", item)
	if item.Type == models.TypeBug {
		a.publish(projectID, "bug.created", item)
	}
	c.JSON(http.StatusCreated, item)
}

func (a *API) ListWorkItems(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	q := a.DB.Where("project_id = ?", projectID).Preload("Assignee")
	if t := c.Query("type"); t != "" {
		q = q.Where("type = ?", t)
	}
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	var items []models.WorkItem
	if err := q.Order("id desc").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (a *API) GetWorkItem(c *gin.Context) {
	id, _ := idParam(c, "itemID")
	var item models.WorkItem
	if err := a.DB.Preload("Assignee").Preload("Reporter").Preload("Children").
		Preload("Comments.Author").Preload("Attachments.Uploader").
		First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (a *API) UpdateWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	var item models.WorkItem
	if err := a.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	allowed := map[string]bool{
		"title": true, "description": true, "status": true, "priority": true,
		"story_points": true, "estimate_hours": true, "remaining_hours": true,
		"assignee_id": true, "parent_id": true, "sprint_id": true, "labels": true,
		"order_index": true, "acceptance_criteria": true, "blocked": true,
	}
	updates := map[string]any{}
	for k, v := range req {
		if allowed[k] {
			updates[k] = v
		}
	}
	if err := a.DB.Model(&item).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.First(&item, id)
	a.Svc.SyncTypedWorkItem(&item)
	action := "updated"
	switch item.Type {
	case models.TypeStory:
		action = models.AuditStoryUpdated
	case models.TypeTask:
		action = models.AuditTaskUpdated
	case models.TypeBug:
		action = "bug_updated"
	}
	a.Svc.LogActivity(item.ProjectID, cl.UserID, action, string(item.Type), item.ID, item.Key+": "+item.Title)
	if item.SprintID != nil {
		_ = a.Svc.SnapshotBurndown(*item.SprintID)
	}
	a.publish(item.ProjectID, "work_item.updated", item)
	c.JSON(http.StatusOK, item)
}

func (a *API) DeleteWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	itemID, _ := idParam(c, "itemID")
	item, err := a.Svc.DeleteWorkItem(itemID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "work_item.deleted", item)
	c.JSON(http.StatusOK, gin.H{"status": "deleted", "item": item})
}

func (a *API) UpdateWorkItemStatus(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	var req struct {
		Status   models.WorkItemStatus `json:"status" binding:"required"`
		SprintID *uint                 `json:"sprint_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status required"})
		return
	}
	// Pull backlog candidates onto the sprint when moving into a workflow column.
	if req.SprintID != nil && *req.SprintID > 0 && req.Status != models.StatusBacklog {
		if _, err := a.Svc.MoveToSprint(id, *req.SprintID, cl.UserID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	item, err := a.Svc.UpdateWorkItemStatus(id, req.Status, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "board.updated", item)
	c.JSON(http.StatusOK, item)
}

func (a *API) MoveToSprint(c *gin.Context) {
	cl := middleware.Claims(c)
	itemID, _ := idParam(c, "itemID")
	var req struct {
		SprintID uint `json:"sprint_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sprint_id required"})
		return
	}
	item, err := a.Svc.MoveToSprint(itemID, req.SprintID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "sprint.backlog_changed", item)
	c.JSON(http.StatusOK, item)
}

func (a *API) ProductBacklog(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	items, err := a.Svc.ProductBacklog(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (a *API) Board(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprintID *uint
	if v := c.Query("sprint_id"); v != "" {
		id, err := parseUint(v)
		if err == nil {
			sprintID = &id
		}
	}
	board, err := a.Svc.Board(projectID, sprintID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, board)
}
