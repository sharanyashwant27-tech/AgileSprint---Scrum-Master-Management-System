package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

// restProjectID resolves project context for clean REST routes from (in order):
// path param, query ?project_id=, header X-Project-ID, or JSON body field project_id.
func (a *API) restProjectID(c *gin.Context) (uint, error) {
	if id, err := idParam(c, "projectID"); err == nil && id > 0 {
		return id, nil
	}
	if v := c.Query("project_id"); v != "" {
		if id, err := parseUint(v); err == nil && id > 0 {
			return id, nil
		}
	}
	if v := c.GetHeader("X-Project-ID"); v != "" {
		if id, err := parseUint(v); err == nil && id > 0 {
			return id, nil
		}
	}
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		body, err := io.ReadAll(c.Request.Body)
		if err == nil && len(body) > 0 {
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			var peek struct {
				ProjectID uint `json:"project_id"`
			}
			if json.Unmarshal(body, &peek) == nil && peek.ProjectID > 0 {
				return peek.ProjectID, nil
			}
		}
	}
	return 0, errMissingProject
}

var errMissingProject = errString("project_id required (query, X-Project-ID header, or body)")

type errString string

func (e errString) Error() string { return string(e) }

func (a *API) setPathParam(c *gin.Context, key, value string) {
	for i := range c.Params {
		if c.Params[i].Key == key {
			c.Params[i].Value = value
			return
		}
	}
	c.Params = append(c.Params, gin.Param{Key: key, Value: value})
}

// Dashboard — GET /dashboard?project_id=
func (a *API) Dashboard(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rep, err := a.Svc.ProjectReport(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var sprints []models.Sprint
	_ = a.DB.Where("project_id = ?", projectID).Order("id desc").Find(&sprints)
	vel, _ := a.Svc.BuildVelocity(projectID, 4)
	var activities []models.ActivityLog
	_ = a.DB.Where("project_id = ?", projectID).Preload("Actor").Order("id desc").Limit(20).Find(&activities)

	var active *models.Sprint
	if rep.ActiveSprint != nil {
		active = rep.ActiveSprint
	} else {
		for i := range sprints {
			if sprints[i].Status == models.SprintActive {
				active = &sprints[i]
				break
			}
		}
	}

	var sprintItems []models.WorkItem
	var burndown any
	if active != nil {
		sprintItems, _ = a.Svc.SprintBacklog(active.ID)
		if series, err := a.Svc.BuildBurndown(active.ID); err == nil {
			burndown = series
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"project_id":      projectID,
		"report":          rep,
		"sprints":         sprints,
		"active_sprint":   active,
		"sprint_items":    sprintItems,
		"velocity":        vel,
		"recent_activity": activities,
		"burndown":        burndown,
		"generated_at":    time.Now(),
	})
}

// RESTCreateProject — POST /projects  { organization_id, name, ... }
func (a *API) RESTCreateProject(c *gin.Context) {
	cl := middleware.Claims(c)
	var req struct {
		OrganizationID    uint             `json:"organization_id" binding:"required"`
		Name              string           `json:"name" binding:"required"`
		Key               string           `json:"key"`
		Description       string           `json:"description"`
		BoardType         models.BoardType `json:"board_type"`
		ScrumMasterEmail  string           `json:"scrum_master_email"`
		ProductOwnerEmail string           `json:"product_owner_email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "organization_id and name required"})
		return
	}
	a.setPathParam(c, "orgID", itoa(req.OrganizationID))
	// Reuse CreateProject by rewriting body is awkward; call service directly.
	p, err := a.Svc.CreateProject(req.OrganizationID, req.Name, req.Key, req.Description, req.BoardType, cl.UserID, models.RoleScrumMaster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if req.ScrumMasterEmail != "" {
		var u models.User
		if a.DB.Where("email = ?", req.ScrumMasterEmail).First(&u).Error == nil {
			_, _ = a.Svc.AssignScrumMaster(p.ID, u.ID, cl.UserID)
		}
	}
	if req.ProductOwnerEmail != "" {
		var u models.User
		if a.DB.Where("email = ?", req.ProductOwnerEmail).First(&u).Error == nil {
			_, _ = a.Svc.AssignProductOwner(p.ID, u.ID, cl.UserID)
		}
	}
	a.DB.Preload("Members.User").First(p, p.ID)
	a.publish(p.ID, "project.created", p)
	c.JSON(http.StatusCreated, p)
}

// RESTBacklog — GET /backlog?project_id=
func (a *API) RESTBacklog(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.setPathParam(c, "projectID", itoa(projectID))
	a.ProductBacklog(c)
}

// RESTBoard — GET /board?project_id=&sprint_id=
func (a *API) RESTBoard(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.setPathParam(c, "projectID", itoa(projectID))
	a.Board(c)
}

// RESTReports — GET /reports?project_id=&sprint_id=
func (a *API) RESTReports(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.setPathParam(c, "projectID", itoa(projectID))
	a.GenerateReports(c)
}

// RESTCreateStory — POST /story  { project_id, title, ... }
func (a *API) RESTCreateStory(c *gin.Context) {
	a.restCreateTypedWorkItem(c, models.TypeStory)
}

// RESTCreateTask — POST /task  { project_id, title, ... }
func (a *API) RESTCreateTask(c *gin.Context) {
	a.restCreateTypedWorkItem(c, models.TypeTask)
}

func (a *API) restCreateTypedWorkItem(c *gin.Context, typ models.WorkItemType) {
	cl := middleware.Claims(c)
	var req struct {
		ProjectID          uint                  `json:"project_id"`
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "title required"})
		return
	}
	projectID := req.ProjectID
	if projectID == 0 {
		if id, err := a.restProjectID(c); err == nil {
			projectID = id
		}
	}
	if projectID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id required"})
		return
	}
	item := models.WorkItem{
		ProjectID: projectID, Type: typ, Title: req.Title, Description: req.Description,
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
	c.JSON(http.StatusCreated, item)
}

// RESTUpdateStory — PUT /story/:id
func (a *API) RESTUpdateStory(c *gin.Context) {
	a.restUpdateTypedWorkItem(c, models.TypeStory)
}

// RESTUpdateTask — PUT /task/:id
func (a *API) RESTUpdateTask(c *gin.Context) {
	a.restUpdateTypedWorkItem(c, models.TypeTask)
}

func (a *API) restUpdateTypedWorkItem(c *gin.Context, typ models.WorkItemType) {
	id, err := idParam(c, "id")
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var item models.WorkItem
	if err := a.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if item.Type != typ {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item is not a " + string(typ)})
		return
	}
	a.setPathParam(c, "itemID", itoa(id))
	a.UpdateWorkItem(c)
}

// RESTDeleteStory — DELETE /story/:id
func (a *API) RESTDeleteStory(c *gin.Context) {
	id, err := idParam(c, "id")
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var item models.WorkItem
	if err := a.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if item.Type != models.TypeStory {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item is not a story"})
		return
	}
	a.setPathParam(c, "itemID", itoa(id))
	a.DeleteWorkItem(c)
}

// RESTCreateSprint — POST /sprint  { project_id, name, ... }
func (a *API) RESTCreateSprint(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.setPathParam(c, "projectID", itoa(projectID))
	a.CreateSprint(c)
}

// RESTCreateStandup — POST /standup  { project_id, ... }
func (a *API) RESTCreateStandup(c *gin.Context) {
	projectID, err := a.restProjectID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.setPathParam(c, "projectID", itoa(projectID))
	a.CreateStandup(c)
}

// RESTCreateRetro — POST /retro  { sprint_id, summary }
func (a *API) RESTCreateRetro(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	var peek struct {
		SprintID uint `json:"sprint_id"`
	}
	if json.Unmarshal(body, &peek) != nil || peek.SprintID == 0 {
		if v := c.Query("sprint_id"); v != "" {
			if id, e := parseUint(v); e == nil {
				peek.SprintID = id
			}
		}
	}
	if peek.SprintID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sprint_id required"})
		return
	}
	a.setPathParam(c, "sprintID", itoa(peek.SprintID))
	a.CreateRetro(c)
}

func itoa(n uint) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
