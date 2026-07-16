package handlers

import (
	"net/http"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetSprintGoal — Product Owner / Scrum Master: define the sprint goal.
func (a *API) SetSprintGoal(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "sprintID")
	var req struct {
		Goal string `json:"goal"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	sprint, err := a.Svc.SetSprintGoal(id, req.Goal, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(sprint.ProjectID, "sprint.updated", sprint)
	c.JSON(http.StatusOK, sprint)
}

// AssignWorkItem — Scrum Master: assign a story/task to a developer.
func (a *API) AssignWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	var req struct {
		AssigneeID *uint `json:"assignee_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	item, err := a.Svc.AssignWorkItem(id, req.AssigneeID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "work_item.updated", item)
	c.JSON(http.StatusOK, item)
}

// AcceptWorkItem — Product Owner: accept (or revoke acceptance of) a story.
func (a *API) AcceptWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	var req struct {
		Accepted *bool `json:"accepted"`
	}
	_ = c.ShouldBindJSON(&req)
	accepted := true
	if req.Accepted != nil {
		accepted = *req.Accepted
	}
	item, err := a.Svc.AcceptWorkItem(id, cl.UserID, accepted)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "work_item.updated", item)
	c.JSON(http.StatusOK, item)
}

// LogWork — Developer: log time spent against a work item.
func (a *API) LogWork(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	var req struct {
		Hours       float64 `json:"hours" binding:"required"`
		Description string  `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hours required"})
		return
	}
	wl, err := a.Svc.LogWork(id, cl.UserID, req.Hours, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, wl)
}

// ListWorkLogs — anyone on the project: view work logs for an item.
func (a *API) ListWorkLogs(c *gin.Context) {
	id, _ := idParam(c, "itemID")
	logs, err := a.Svc.ListWorkLogs(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

// CompleteWorkItem — Developer: mark an assigned item as done.
func (a *API) CompleteWorkItem(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "itemID")
	item, err := a.Svc.CompleteWorkItem(id, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(item.ProjectID, "board.updated", item)
	c.JSON(http.StatusOK, item)
}

// MyWorkItems — Developer: list items assigned to the caller.
func (a *API) MyWorkItems(c *gin.Context) {
	cl := middleware.Claims(c)
	var projectID uint
	if v := c.Query("project_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			projectID = id
		}
	}
	items, err := a.Svc.AssignedWorkItems(cl.UserID, projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}
