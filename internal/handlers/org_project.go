package handlers

import (
	"net/http"
	"strings"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

func (a *API) CreateOrganization(c *gin.Context) {
	cl := middleware.Claims(c)
	if cl.SystemRole != models.SystemRoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
		return
	}
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	org, err := a.Svc.CreateOrganization(req.Name, req.Description, cl.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, org)
}

func (a *API) ListOrganizations(c *gin.Context) {
	cl := middleware.Claims(c)
	orgs, err := a.Svc.ListOrganizations(cl.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orgs)
}

func (a *API) GetOrganization(c *gin.Context) {
	id, err := idParam(c, "orgID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var org models.Organization
	if err := a.DB.Preload("Members.User").Preload("Projects").First(&org, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "organization not found"})
		return
	}
	c.JSON(http.StatusOK, org)
}

func (a *API) AddOrgMember(c *gin.Context) {
	orgID, _ := idParam(c, "orgID")
	var req struct {
		UserID uint        `json:"user_id"`
		Email  string      `json:"email"`
		Role   models.Role `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.Role == "" {
		req.Role = models.RoleDeveloper
	}
	if req.UserID == 0 && req.Email != "" {
		var u models.User
		if err := a.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		req.UserID = u.ID
	}
	m, err := a.Svc.AddOrgMember(orgID, req.UserID, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, m)
}

func (a *API) CreateProject(c *gin.Context) {
	cl := middleware.Claims(c)
	orgID, _ := idParam(c, "orgID")
	var req struct {
		Name              string           `json:"name" binding:"required"`
		Key               string           `json:"key"`
		Description       string           `json:"description"`
		BoardType         models.BoardType `json:"board_type"`
		ScrumMasterEmail  string           `json:"scrum_master_email"`
		ProductOwnerEmail string           `json:"product_owner_email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	p, err := a.Svc.CreateProject(orgID, req.Name, req.Key, req.Description, req.BoardType, cl.UserID, models.RoleScrumMaster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if req.ScrumMasterEmail != "" && !strings.EqualFold(req.ScrumMasterEmail, cl.Email) {
		var u models.User
		if err := a.DB.Where("email = ?", req.ScrumMasterEmail).First(&u).Error; err == nil {
			_, _ = a.Svc.AssignScrumMaster(p.ID, u.ID, cl.UserID)
		}
	}
	if req.ProductOwnerEmail != "" {
		var u models.User
		if err := a.DB.Where("email = ?", req.ProductOwnerEmail).First(&u).Error; err == nil {
			_, _ = a.Svc.AssignProductOwner(p.ID, u.ID, cl.UserID)
		}
	}
	a.DB.Preload("Members.User").First(p, p.ID)
	a.publish(p.ID, "project.created", p)
	c.JSON(http.StatusCreated, p)
}

func (a *API) ListProjects(c *gin.Context) {
	cl := middleware.Claims(c)
	var orgID uint
	if id, err := idParam(c, "orgID"); err == nil && id > 0 {
		orgID = id
	} else if v := c.Query("org_id"); v != "" {
		if id, err := parseUint(v); err == nil {
			orgID = id
		}
	}
	includeArchived := c.Query("include_archived") == "1" || c.Query("include_archived") == "true"
	var projects []models.Project
	var err error
	if includeArchived {
		projects, err = a.Svc.ListProjectsOpts(orgID, cl.UserID, true)
	} else {
		projects, err = a.Svc.ListProjects(orgID, cl.UserID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, projects)
}

func (a *API) GetProject(c *gin.Context) {
	id, err := idParam(c, "projectID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var p models.Project
	if err := a.DB.Preload("Members.User").First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (a *API) AddProjectMember(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	var req struct {
		UserID uint        `json:"user_id"`
		Email  string      `json:"email"`
		Role   models.Role `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.Role == "" {
		req.Role = models.RoleDeveloper
	}
	if req.UserID == 0 && req.Email != "" {
		var u models.User
		if err := a.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		req.UserID = u.ID
	}
	m, err := a.Svc.AddProjectMemberAudit(projectID, req.UserID, cl.UserID, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "team.member_added", m)
	c.JSON(http.StatusCreated, m)
}

func (a *API) ListProjectMembers(c *gin.Context) {
	projectID, _ := idParam(c, "projectID")
	var members []models.ProjectMember
	if err := a.DB.Where("project_id = ?", projectID).Preload("User").Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, members)
}
