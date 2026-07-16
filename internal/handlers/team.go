package handlers

import (
	"net/http"
	"time"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

func (a *API) CreateTeam(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var proj models.Project
	if err := a.DB.First(&proj, projectID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	var req struct {
		Name           string  `json:"name" binding:"required"`
		Description    string  `json:"description"`
		CapacityPoints int     `json:"capacity_points"`
		CapacityHours  float64 `json:"capacity_hours"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	t := models.Team{
		OrganizationID: proj.OrganizationID,
		ProjectID:      &projectID,
		Name:           req.Name,
		Description:    req.Description,
		CapacityPoints: req.CapacityPoints,
		CapacityHours:  req.CapacityHours,
	}
	if err := a.Svc.CreateTeam(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("Members.User").First(&t, t.ID)
	c.JSON(http.StatusCreated, t)
}

func (a *API) ListTeams(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	list, err := a.Svc.ListTeams(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (a *API) GetTeam(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	t, err := a.Svc.GetTeam(teamID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (a *API) UpdateTeam(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	allowed := map[string]bool{
		"name": true, "description": true,
		"capacity_points": true, "capacity_hours": true,
	}
	updates := map[string]any{}
	for k, v := range req {
		if allowed[k] {
			updates[k] = v
		}
	}
	t, err := a.Svc.UpdateTeam(teamID, updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (a *API) DeleteTeam(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	if err := a.Svc.RemoveTeam(teamID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) AddTeamMember(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	var req struct {
		Email           string      `json:"email"`
		UserID          uint        `json:"user_id"`
		Role            models.Role `json:"role"`
		CapacityHours   float64     `json:"capacity_hours"`
		AvailabilityPct int         `json:"availability_pct"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	userID := req.UserID
	if userID == 0 && req.Email != "" {
		var u models.User
		if err := a.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		userID = u.ID
	}
	if userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email or user_id required"})
		return
	}
	m, err := a.Svc.AddTeamMember(teamID, userID, req.Role, req.CapacityHours, req.AvailabilityPct)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Also ensure they are on the project roster when team is project-linked.
	if pid, err := a.Svc.ProjectIDOfTeam(teamID); err == nil {
		role := req.Role
		if role == "" {
			role = models.RoleDeveloper
		}
		cl := middleware.Claims(c)
		_, _ = a.Svc.AddProjectMemberAudit(pid, userID, cl.UserID, role)
	}
	c.JSON(http.StatusCreated, m)
}

func (a *API) UpdateTeamMemberHandler(c *gin.Context) {
	memberID, _ := idParam(c, "teamMemberID")
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	allowed := map[string]bool{
		"role": true, "capacity_hours": true, "availability_pct": true,
	}
	updates := map[string]any{}
	for k, v := range req {
		if allowed[k] {
			updates[k] = v
		}
	}
	m, err := a.Svc.UpdateTeamMember(memberID, updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, m)
}

func (a *API) RemoveTeamMemberHandler(c *gin.Context) {
	memberID, _ := idParam(c, "teamMemberID")
	if err := a.Svc.RemoveTeamMember(memberID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) TeamCapacity(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	from, to := parseDateRange(c)
	plan, err := a.Svc.TeamCapacity(teamID, from, to)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, plan)
}

func (a *API) TeamAvailability(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	on := time.Now()
	if v := c.Query("date"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			on = t
		}
	}
	rows, err := a.Svc.TeamAvailability(teamID, on)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"date": on.Format("2006-01-02"), "members": rows})
}

func (a *API) ListLeaves(c *gin.Context) {
	teamID, _ := idParam(c, "teamID")
	from, to := parseDateRange(c)
	var fromPtr, toPtr *time.Time
	if !from.IsZero() {
		fromPtr = &from
	}
	if !to.IsZero() {
		toPtr = &to
	}
	list, err := a.Svc.ListLeaves(teamID, fromPtr, toPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (a *API) AddLeave(c *gin.Context) {
	_ = middleware.Claims(c)
	teamID, _ := idParam(c, "teamID")
	var req struct {
		UserID    uint             `json:"user_id" binding:"required"`
		LeaveType models.LeaveType `json:"leave_type"`
		StartDate string           `json:"start_date" binding:"required"`
		EndDate   string           `json:"end_date" binding:"required"`
		Notes     string           `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, start_date, end_date required"})
		return
	}
	start, err1 := time.Parse("2006-01-02", req.StartDate)
	end, err2 := time.Parse("2006-01-02", req.EndDate)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dates must be YYYY-MM-DD"})
		return
	}
	entry := models.LeaveEntry{
		TeamID: teamID, UserID: req.UserID, LeaveType: req.LeaveType,
		StartDate: start, EndDate: end, Notes: req.Notes,
	}
	if err := a.Svc.AddLeave(&entry); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.DB.Preload("User").First(&entry, entry.ID)
	c.JSON(http.StatusCreated, entry)
}

func (a *API) DeleteLeave(c *gin.Context) {
	leaveID, _ := idParam(c, "leaveID")
	if err := a.Svc.DeleteLeave(leaveID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func parseDateRange(c *gin.Context) (time.Time, time.Time) {
	var from, to time.Time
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
	if from.IsZero() {
		from = time.Now().Truncate(24 * time.Hour)
	}
	if to.IsZero() {
		to = from.AddDate(0, 0, 14)
	}
	return from, to
}
