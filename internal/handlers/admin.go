package handlers

import (
	"net/http"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

// AdminCreateOrganization — Admin: create organization
func (a *API) AdminCreateOrganization(c *gin.Context) {
	cl := middleware.Claims(c)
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

// AdminListOrganizations — Admin: list all organizations
func (a *API) AdminListOrganizations(c *gin.Context) {
	orgs, err := a.Svc.ListAllOrganizations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orgs)
}

// AdminCreateUser — Admin: create users
func (a *API) AdminCreateUser(c *gin.Context) {
	var req struct {
		Name       string            `json:"name" binding:"required"`
		Email      string            `json:"email" binding:"required,email"`
		Password   string            `json:"password" binding:"required,min=6"`
		SystemRole models.SystemRole `json:"system_role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, email and password required"})
		return
	}
	user, err := a.Svc.CreateUser(req.Name, req.Email, req.Password, req.SystemRole)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

// AdminListUsers — Admin: list all users
func (a *API) AdminListUsers(c *gin.Context) {
	users, err := a.Svc.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// AdminListOrgMembers — Admin: manage teams (list org members)
func (a *API) AdminListOrgMembers(c *gin.Context) {
	orgID, err := idParam(c, "orgID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid org id"})
		return
	}
	var members []models.OrgMember
	if err := a.DB.Where("organization_id = ?", orgID).Preload("User").Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, members)
}

// AdminUpdateOrgMember — Admin: update team member role
func (a *API) AdminUpdateOrgMember(c *gin.Context) {
	memberID, err := idParam(c, "memberID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member id"})
		return
	}
	var req struct {
		Role models.Role `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role required"})
		return
	}
	m, err := a.Svc.UpdateOrgMemberRole(memberID, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, m)
}

// AdminRemoveOrgMember — Admin: remove team member from organization
func (a *API) AdminRemoveOrgMember(c *gin.Context) {
	memberID, err := idParam(c, "memberID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member id"})
		return
	}
	if err := a.Svc.RemoveOrgMember(memberID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// AdminUpdateProjectMember — Admin: manage project team roles
func (a *API) AdminUpdateProjectMember(c *gin.Context) {
	cl := middleware.Claims(c)
	memberID, err := idParam(c, "memberID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member id"})
		return
	}
	var req struct {
		Role models.Role `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role required"})
		return
	}
	m, err := a.Svc.UpdateProjectMemberRole(memberID, cl.UserID, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, m)
}

// AdminRemoveProjectMember — Admin: remove project team member
func (a *API) AdminRemoveProjectMember(c *gin.Context) {
	cl := middleware.Claims(c)
	memberID, err := idParam(c, "memberID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member id"})
		return
	}
	if err := a.Svc.RemoveProjectMember(memberID, cl.UserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// AdminAssignScrumMaster — Admin: assign Scrum Masters to a project
func (a *API) AdminAssignScrumMaster(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, err := idParam(c, "projectID")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	var req struct {
		UserID uint   `json:"user_id"`
		Email  string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.UserID == 0 && req.Email != "" {
		var u models.User
		if err := a.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		req.UserID = u.ID
	}
	if req.UserID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id or email required"})
		return
	}
	m, err := a.Svc.AssignScrumMaster(projectID, req.UserID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "team.scrum_master_assigned", m)
	c.JSON(http.StatusOK, m)
}

// AdminReport — Admin: platform-wide reports
func (a *API) AdminReport(c *gin.Context) {
	rep, err := a.Svc.AdminReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rep)
}
