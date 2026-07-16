package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/services"
	"github.com/gin-gonic/gin"
)

func (a *API) Burndown(c *gin.Context) {
	sprintID, _ := idParam(c, "sprintID")
	series, err := a.Svc.BuildBurndown(sprintID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sprint not found"})
		return
	}
	c.JSON(http.StatusOK, series)
}

func (a *API) Velocity(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	limit := 4
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 20 {
			limit = n
		}
	}
	series, err := a.Svc.BuildVelocity(projectID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, series)
}

func (a *API) GenerateReports(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprintID *uint
	if v := c.Query("sprint_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			sprintID = &id
		}
	}
	rep, err := a.Svc.GenerateReports(projectID, sprintID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rep)
}

func (a *API) ProjectReport(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	cacheKey := fmt.Sprintf("report:%d", projectID)
	if a.Redis != nil && a.Redis.Available() {
		var cached any
		if ok, _ := a.Redis.GetJSON(context.Background(), cacheKey, &cached); ok {
			c.JSON(http.StatusOK, cached)
			return
		}
	}
	rep, err := a.Svc.ProjectReport(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if a.Redis != nil && a.Redis.Available() {
		_ = a.Redis.SetJSON(context.Background(), cacheKey, rep, 30*time.Second)
	}
	c.JSON(http.StatusOK, rep)
}

func (a *API) Activity(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var logs []models.ActivityLog
	if err := a.DB.Where("project_id = ?", projectID).Preload("Actor").
		Order("id desc").Limit(50).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

// AuditLogs — filtered audit trail for login, task/story updates, sprints, deletes, permissions.
func (a *API) AuditLogs(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	f := services.AuditFilter{
		ProjectID:  projectID,
		Action:     c.Query("action"),
		EntityType: c.Query("entity_type"),
	}
	if actor := c.Query("actor_id"); actor != "" {
		if id, err := strconv.ParseUint(actor, 10, 64); err == nil {
			f.ActorID = uint(id)
		}
	}
	if lim := c.Query("limit"); lim != "" {
		if n, err := strconv.Atoi(lim); err == nil {
			f.Limit = n
		}
	}
	if from := c.Query("from"); from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			f.From = &t
		}
	}
	if to := c.Query("to"); to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			end := t.Add(24*time.Hour - time.Nanosecond)
			f.To = &end
		}
	}
	logs, err := a.Svc.ListAuditLogs(f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

func (a *API) CreateStandup(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	var req struct {
		SprintID *uint  `json:"sprint_id"`
		Date     string `json:"date"`
		Notes    string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	day := time.Now().Truncate(24 * time.Hour)
	if req.Date != "" {
		if t, err := time.Parse("2006-01-02", req.Date); err == nil {
			day = t
		}
	}
	// One standup per project per calendar day.
	var existing models.DailyStandup
	if err := a.DB.Where("project_id = ? AND date = ?", projectID, day).First(&existing).Error; err == nil {
		a.DB.Preload("Updates.User").First(&existing, existing.ID)
		c.JSON(http.StatusOK, existing)
		return
	}
	if req.SprintID == nil {
		var active models.Sprint
		if err := a.DB.Where("project_id = ? AND status = ?", projectID, models.SprintActive).
			Order("id desc").First(&active).Error; err == nil {
			req.SprintID = &active.ID
		}
	}
	su := models.DailyStandup{
		ProjectID: projectID, SprintID: req.SprintID, Date: day,
		Notes: req.Notes, CreatedBy: cl.UserID,
	}
	if err := a.DB.Create(&su).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "standup.created", su)
	c.JSON(http.StatusCreated, su)
}

func (a *API) ListStandups(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var list []models.DailyStandup
	if err := a.DB.Where("project_id = ?", projectID).Preload("Updates.User").
		Order("date desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (a *API) AddStandupUpdate(c *gin.Context) {
	cl := middleware.Claims(c)
	standupID, _ := idParam(c, "standupID")
	var req struct {
		Yesterday string `json:"yesterday"`
		Today     string `json:"today"`
		Blockers  string `json:"blockers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if strings.TrimSpace(req.Yesterday) == "" && strings.TrimSpace(req.Today) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "yesterday or today is required"})
		return
	}

	var existing models.StandupUpdate
	err := a.DB.Where("daily_standup_id = ? AND user_id = ?", standupID, cl.UserID).First(&existing).Error
	if err == nil {
		existing.Yesterday = req.Yesterday
		existing.Today = req.Today
		existing.Blockers = req.Blockers
		if err := a.DB.Save(&existing).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		a.DB.Preload("User").First(&existing, existing.ID)
		c.JSON(http.StatusOK, existing)
		return
	}

	up := models.StandupUpdate{
		DailyStandupID: standupID, UserID: cl.UserID,
		Yesterday: req.Yesterday, Today: req.Today, Blockers: req.Blockers,
	}
	if err := a.DB.Create(&up).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("User").First(&up, up.ID)
	c.JSON(http.StatusCreated, up)
}

func (a *API) SaveReview(c *gin.Context) {
	cl := middleware.Claims(c)
	sprintID, _ := idParam(c, "sprintID")
	var req struct {
		Summary             string `json:"summary"`
		DemoNotes           string `json:"demo_notes"`
		StakeholderFeedback string `json:"stakeholder_feedback"`
		AcceptedItems       *int   `json:"accepted_items"`
		RejectedItems       *int   `json:"rejected_items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	acceptedCount, rejectedCount := a.reviewAcceptanceCounts(sprintID)
	if req.AcceptedItems != nil {
		acceptedCount = *req.AcceptedItems
	}
	if req.RejectedItems != nil {
		rejectedCount = *req.RejectedItems
	}

	var rev models.SprintReview
	err := a.DB.Where("sprint_id = ?", sprintID).First(&rev).Error
	if err == nil {
		rev.Summary = req.Summary
		rev.DemoNotes = req.DemoNotes
		rev.StakeholderFeedback = req.StakeholderFeedback
		rev.AcceptedItems = acceptedCount
		rev.RejectedItems = rejectedCount
		rev.HeldAt = time.Now()
		if err := a.DB.Save(&rev).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, rev)
		return
	}

	rev = models.SprintReview{
		SprintID: sprintID, Summary: req.Summary, DemoNotes: req.DemoNotes,
		StakeholderFeedback: req.StakeholderFeedback, AcceptedItems: acceptedCount,
		RejectedItems: rejectedCount, HeldAt: time.Now(), CreatedBy: cl.UserID,
	}
	if err := a.DB.Create(&rev).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, rev)
}

func (a *API) reviewAcceptanceCounts(sprintID uint) (accepted, rejected int) {
	var items []models.WorkItem
	_ = a.DB.Where("sprint_id = ? AND status = ? AND type IN ?", sprintID, models.StatusDone,
		[]models.WorkItemType{models.TypeStory, models.TypeBug}).Find(&items)
	for _, it := range items {
		if it.Accepted {
			accepted++
		} else {
			rejected++
		}
	}
	return accepted, rejected
}

func (a *API) GetReview(c *gin.Context) {
	sprintID, _ := idParam(c, "sprintID")

	var rev models.SprintReview
	hasReview := a.DB.Where("sprint_id = ?", sprintID).First(&rev).Error == nil

	var completed []models.WorkItem
	if err := a.DB.Where("sprint_id = ? AND status = ? AND type IN ?", sprintID, models.StatusDone,
		[]models.WorkItemType{models.TypeStory, models.TypeBug}).
		Preload("Assignee").Order("id asc").Find(&completed).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	accepted := 0
	for _, it := range completed {
		if it.Accepted {
			accepted++
		}
	}

	out := gin.H{
		"sprint_id":          sprintID,
		"completed_stories":  completed,
		"completed_count":    len(completed),
		"accepted_count":     accepted,
		"pending_acceptance": len(completed) - accepted,
		"review":             nil,
	}
	if hasReview {
		out["review"] = rev
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) CreateRetro(c *gin.Context) {
	cl := middleware.Claims(c)
	sprintID, _ := idParam(c, "sprintID")
	var req struct {
		Summary string `json:"summary"`
	}
	_ = c.ShouldBindJSON(&req)

	var retro models.SprintRetrospective
	if err := a.DB.Where("sprint_id = ?", sprintID).First(&retro).Error; err == nil {
		if req.Summary != "" {
			retro.Summary = req.Summary
			retro.HeldAt = time.Now()
			_ = a.DB.Save(&retro)
		}
		a.DB.Preload("Items.Assignee").First(&retro, retro.ID)
		c.JSON(http.StatusOK, retro)
		return
	}

	retro = models.SprintRetrospective{
		SprintID: sprintID, Summary: req.Summary, HeldAt: time.Now(), CreatedBy: cl.UserID,
	}
	if err := a.DB.Create(&retro).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Items.Assignee").First(&retro, retro.ID)
	c.JSON(http.StatusCreated, retro)
}

func (a *API) GetRetro(c *gin.Context) {
	sprintID, _ := idParam(c, "sprintID")
	var retro models.SprintRetrospective
	has := a.DB.Where("sprint_id = ?", sprintID).Preload("Items.Assignee").First(&retro).Error == nil

	wentWell, improve, actions := []models.RetroItem{}, []models.RetroItem{}, []models.RetroItem{}
	if has {
		for _, it := range retro.Items {
			switch it.Category {
			case models.RetroWentWell:
				wentWell = append(wentWell, it)
			case models.RetroImprove:
				improve = append(improve, it)
			case models.RetroActionItem:
				actions = append(actions, it)
			}
		}
	}

	out := gin.H{
		"sprint_id":     sprintID,
		"retro":         nil,
		"went_well":     wentWell,
		"didnt_go_well": improve,
		"action_items":  actions,
	}
	if has {
		out["retro"] = retro
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) AddRetroItem(c *gin.Context) {
	retroID, _ := idParam(c, "retroID")
	var req struct {
		Category   models.RetroCategory `json:"category" binding:"required"`
		Content    string               `json:"content" binding:"required"`
		AssigneeID *uint                `json:"assignee_id"`
		DueDate    *string              `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category and content required"})
		return
	}
	switch req.Category {
	case models.RetroWentWell, models.RetroImprove, models.RetroActionItem:
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category"})
		return
	}

	item := models.RetroItem{
		RetrospectiveID: retroID,
		Category:        req.Category,
		Content:         strings.TrimSpace(req.Content),
		AssigneeID:      req.AssigneeID,
	}
	if req.DueDate != nil && *req.DueDate != "" {
		if t, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
			item.DueDate = &t
		}
	}
	if err := a.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Assignee").First(&item, item.ID)
	c.JSON(http.StatusCreated, item)
}

func (a *API) UpdateRetroItem(c *gin.Context) {
	itemID, _ := idParam(c, "retroItemID")
	var item models.RetroItem
	if err := a.DB.First(&item, itemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var req struct {
		Content    *string `json:"content"`
		AssigneeID *uint   `json:"assignee_id"`
		DueDate    *string `json:"due_date"`
		Done       *bool   `json:"done"`
		ClearOwner bool    `json:"clear_owner"`
		ClearDue   bool    `json:"clear_due"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.Content != nil {
		item.Content = strings.TrimSpace(*req.Content)
	}
	if req.ClearOwner {
		item.AssigneeID = nil
	} else if req.AssigneeID != nil {
		item.AssigneeID = req.AssigneeID
	}
	if req.ClearDue {
		item.DueDate = nil
	} else if req.DueDate != nil {
		if *req.DueDate == "" {
			item.DueDate = nil
		} else if t, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
			item.DueDate = &t
		}
	}
	if req.Done != nil {
		item.Done = *req.Done
	}
	if err := a.DB.Save(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Assignee").First(&item, item.ID)
	c.JSON(http.StatusOK, item)
}

func (a *API) DeleteRetroItem(c *gin.Context) {
	itemID, _ := idParam(c, "retroItemID")
	if err := a.DB.Delete(&models.RetroItem{}, itemID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) ListNotifications(c *gin.Context) {
	cl := middleware.Claims(c)
	var list []models.Notification
	if err := a.DB.Where("user_id = ?", cl.UserID).Order("id desc").Limit(50).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (a *API) MarkNotificationRead(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "notifID")
	now := time.Now()
	res := a.DB.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", id, cl.UserID).
		Update("read_at", now)
	if res.Error != nil || res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (a *API) MarkAllNotificationsRead(c *gin.Context) {
	cl := middleware.Claims(c)
	now := time.Now()
	a.DB.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", cl.UserID).Update("read_at", now)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (a *API) SearchUsers(c *gin.Context) {
	q := c.Query("q")
	var users []models.User
	db := a.DB.Limit(20)
	if q != "" {
		db = db.Where("email LIKE ? OR name LIKE ?", "%"+q+"%", "%"+q+"%")
	}
	if err := db.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (a *API) Health(c *gin.Context) {
	status := gin.H{"status": "ok", "redis": false, "db": true}
	if a.Redis != nil && a.Redis.Available() {
		status["redis"] = true
	}
	c.JSON(http.StatusOK, status)
}
