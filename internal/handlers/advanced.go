package handlers

import (
	"encoding/csv"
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

func (a *API) SprintHealth(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprintID uint
	if v := c.Query("sprint_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			sprintID = id
		}
	}
	h, err := a.Svc.ComputeSprintHealth(projectID, sprintID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, h)
}

func (a *API) AISprintSummary(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprintID uint
	if v := c.Query("sprint_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			sprintID = id
		}
	}
	out, err := a.Svc.AISprintSummary(a.AI, projectID, sprintID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) AIEstimateStory(c *gin.Context) {
	var req struct {
		Title              string `json:"title"`
		Description        string `json:"description"`
		AcceptanceCriteria string `json:"acceptance_criteria"`
		Labels             string `json:"labels"`
		Priority           string `json:"priority"`
		ItemID             uint   `json:"item_id"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.ItemID > 0 {
		var item models.WorkItem
		if a.DB.First(&item, req.ItemID).Error == nil {
			if req.Title == "" {
				req.Title = item.Title
			}
			if req.Description == "" {
				req.Description = item.Description
			}
			if req.AcceptanceCriteria == "" {
				req.AcceptanceCriteria = item.AcceptanceCriteria
			}
			if req.Labels == "" {
				req.Labels = item.Labels
			}
			if req.Priority == "" {
				req.Priority = string(item.Priority)
			}
		}
	}
	if strings.TrimSpace(req.Title) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title or item_id required"})
		return
	}
	c.JSON(http.StatusOK, a.Svc.AIEstimate(a.AI, req.Title, req.Description, req.AcceptanceCriteria, req.Labels, req.Priority))
}

func (a *API) AIRiskDetection(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var sprintID uint
	if v := c.Query("sprint_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			sprintID = id
		}
	}
	out, err := a.Svc.AIRiskReport(a.AI, projectID, sprintID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) ProjectCalendar(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	from, to := time.Time{}, time.Time{}
	if v := c.Query("from"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			from = t
		}
	}
	if v := c.Query("to"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			to = t
		}
	}
	events, err := a.Svc.ProjectCalendar(projectID, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}

func (a *API) ProjectCalendarICS(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	ics, err := a.Svc.CalendarICS(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "text/calendar; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=project-%d.ics", projectID))
	c.String(http.StatusOK, ics)
}

func (a *API) GetIntegrations(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	st, err := a.Svc.GetIntegrationSettings(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, st)
}

func (a *API) SaveIntegrations(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var req struct {
		SlackWebhook string `json:"slack_webhook"`
		TeamsWebhook string `json:"teams_webhook"`
		EmailEnabled *bool  `json:"email_enabled"`
		CalendarFeed *bool  `json:"calendar_feed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	email, cal := true, true
	if req.EmailEnabled != nil {
		email = *req.EmailEnabled
	}
	if req.CalendarFeed != nil {
		cal = *req.CalendarFeed
	}
	st, err := a.Svc.SaveIntegrationSettings(projectID, req.SlackWebhook, req.TeamsWebhook, email, cal)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, st)
}

func (a *API) ListRBAC(c *gin.Context) {
	out, err := a.Svc.ListRolesWithPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) ActivityTimeline(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	var logs []models.ActivityLog
	if err := a.DB.Where("project_id = ? OR (project_id = 0 AND action = ?)", projectID, models.AuditLogin).
		Preload("Actor").Order("id desc").Limit(limit).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

func (a *API) ExportCSV(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	kind := c.DefaultQuery("kind", "backlog")
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%d.csv", kind, projectID))
	w := csv.NewWriter(c.Writer)
	defer w.Flush()

	switch kind {
	case "audit", "timeline":
		_ = w.Write([]string{"id", "when", "action", "actor", "entity_type", "entity_id", "details", "ip"})
		alist, _ := a.Svc.ListAuditLogs(services.AuditFilter{ProjectID: projectID, Limit: 500})
		for _, l := range alist {
			actor := ""
			if l.Actor != nil {
				actor = l.Actor.Name
			}
			_ = w.Write([]string{
				itoa(l.ID), l.CreatedAt.Format(time.RFC3339), l.Action, actor,
				l.EntityType, itoa(l.EntityID), l.Details, l.IP,
			})
		}
	case "health":
		h, err := a.Svc.ComputeSprintHealth(projectID, 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		_ = w.Write([]string{"metric", "value"})
		_ = w.Write([]string{"sprint", h.SprintName})
		_ = w.Write([]string{"score", strconv.Itoa(h.Score)})
		_ = w.Write([]string{"label", h.Label})
		_ = w.Write([]string{"progress_pct", fmt.Sprintf("%.1f", h.ProgressPct)})
		_ = w.Write([]string{"committed", strconv.Itoa(h.Committed)})
		_ = w.Write([]string{"completed", strconv.Itoa(h.Completed)})
		_ = w.Write([]string{"blocked", strconv.Itoa(h.Blocked)})
	default: // backlog
		_ = w.Write([]string{"key", "type", "title", "status", "priority", "points", "assignee", "sprint_id"})
		items, _ := a.Svc.ProductBacklog(projectID)
		for _, it := range items {
			assignee := ""
			if it.Assignee != nil {
				assignee = it.Assignee.Name
			}
			sid := ""
			if it.SprintID != nil {
				sid = itoa(*it.SprintID)
			}
			_ = w.Write([]string{it.Key, string(it.Type), it.Title, string(it.Status), string(it.Priority),
				strconv.Itoa(it.StoryPoints), assignee, sid})
		}
	}
}

func (a *API) ExportPDF(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	kind := c.DefaultQuery("kind", "report")
	lines := []string{}
	title := "AgileSprint Export"

	switch kind {
	case "health":
		h, err := a.Svc.ComputeSprintHealth(projectID, 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		title = "Sprint Health — " + h.SprintName
		lines = append(lines,
			fmt.Sprintf("Score: %d/100 (%s)", h.Score, h.Label),
			fmt.Sprintf("Progress: %.0f%%  Committed: %d  Done: %d  Remaining: %d", h.ProgressPct, h.Committed, h.Completed, h.Remaining),
			fmt.Sprintf("Blocked: %d  Open bugs: %d  Unassigned: %d", h.Blocked, h.OpenBugs, h.Unassigned),
			"Factors: "+strings.Join(h.Factors, "; "),
		)
	case "ai-summary":
		sum, err := a.Svc.AISprintSummary(a.AI, projectID, 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		title = "AI Sprint Summary"
		lines = append(lines, sum.Headline, sum.Summary, "Wins: "+strings.Join(sum.Wins, " | "),
			"Risks: "+strings.Join(sum.Risks, " | "), "Recs: "+strings.Join(sum.Recommendations, " | "))
	default:
		rep, err := a.Svc.ProjectReport(projectID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		title = fmt.Sprintf("Project Report #%d", projectID)
		lines = append(lines,
			fmt.Sprintf("Total items: %d  Done: %d  Open bugs: %d", rep.TotalItems, rep.DoneItems, rep.OpenBugs),
			fmt.Sprintf("Story points done: %d  Velocity avg: %.1f  Team size: %d", rep.StoryPointsDone, rep.VelocityAvg, rep.TeamSize),
		)
	}

	pdf := services.SimplePDF(title, lines)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%d.pdf", kind, projectID))
	c.Data(http.StatusOK, "application/pdf", pdf)
}

func (a *API) MyPermissions(c *gin.Context) {
	cl := middleware.Claims(c)
	role := ""
	if cl != nil && cl.SystemRole == models.SystemRoleAdmin {
		role = string(models.RoleAdmin)
	} else if pid, err := a.restProjectID(c); err == nil {
		if r, err := a.Svc.UserProjectRole(cl.UserID, pid); err == nil {
			role = string(r)
		}
	}
	if role == "" {
		role = string(models.RoleDeveloper)
	}
	var perms []models.Permission
	var roleDef models.RoleDef
	if a.DB.Where("code = ?", role).First(&roleDef).Error == nil {
		var links []models.RolePermission
		_ = a.DB.Where("role_id = ?", roleDef.ID).Find(&links)
		for _, l := range links {
			var p models.Permission
			if a.DB.First(&p, l.PermissionID).Error == nil {
				perms = append(perms, p)
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"role": role, "permissions": perms})
}
