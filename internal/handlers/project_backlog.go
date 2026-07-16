package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

// UpdateProject — Scrum Master: edit project details.
func (a *API) UpdateProject(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	var req struct {
		Name        string           `json:"name"`
		Description string           `json:"description"`
		BoardType   models.BoardType `json:"board_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	p, err := a.Svc.UpdateProject(projectID, req.Name, req.Description, req.BoardType, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "project.updated", p)
	c.JSON(http.StatusOK, p)
}

// ArchiveProject — Scrum Master: soft-archive a project.
func (a *API) ArchiveProject(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	p, err := a.Svc.ArchiveProject(projectID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "project.archived", p)
	c.JSON(http.StatusOK, p)
}

// UnarchiveProject — Scrum Master: restore an archived project.
func (a *API) UnarchiveProject(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
	p, err := a.Svc.UnarchiveProject(projectID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "project.unarchived", p)
	c.JSON(http.StatusOK, p)
}

// AssignProductOwner — Scrum Master / Admin: set Product Owner on a project.
func (a *API) AssignProductOwner(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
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
	m, err := a.Svc.AssignProductOwner(projectID, req.UserID, cl.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a.publish(projectID, "team.product_owner_assigned", m)
	c.JSON(http.StatusOK, m)
}

// AssignScrumMaster — Scrum Master / Admin: set Scrum Master on a project.
func (a *API) AssignScrumMaster(c *gin.Context) {
	cl := middleware.Claims(c)
	projectID, _ := idParam(c, "projectID")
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

// UpdateProjectMember — Scrum Master: change a member's role.
func (a *API) UpdateProjectMember(c *gin.Context) {
	cl := middleware.Claims(c)
	memberID, _ := idParam(c, "memberID")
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

// RemoveProjectMember — Scrum Master: remove a team member.
func (a *API) RemoveProjectMember(c *gin.Context) {
	cl := middleware.Claims(c)
	memberID, _ := idParam(c, "memberID")
	if err := a.Svc.RemoveProjectMember(memberID, cl.UserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "removed"})
}

// AddComment — any project member can comment on a work item.
func (a *API) AddComment(c *gin.Context) {
	cl := middleware.Claims(c)
	itemID, _ := idParam(c, "itemID")
	var req struct {
		Body string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body required"})
		return
	}
	comment, err := a.Svc.AddComment(itemID, cl.UserID, req.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var item models.WorkItem
	if a.DB.First(&item, itemID).Error == nil {
		a.publish(item.ProjectID, "comment.added", comment)
	}
	c.JSON(http.StatusCreated, comment)
}

// ListComments — list comments for a work item.
func (a *API) ListComments(c *gin.Context) {
	itemID, _ := idParam(c, "itemID")
	list, err := a.Svc.ListComments(itemID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AddAttachment — attach a file (multipart) or URL metadata to a work item.
func (a *API) AddAttachment(c *gin.Context) {
	cl := middleware.Claims(c)
	itemID, _ := idParam(c, "itemID")

	// Prefer multipart file upload when present.
	file, header, err := c.Request.FormFile("file")
	if err == nil {
		defer file.Close()
		dir := filepath.Join("uploads", fmt.Sprintf("item-%d", itemID))
		_ = os.MkdirAll(dir, 0o755)
		safe := strings.ReplaceAll(filepath.Base(header.Filename), "..", "")
		name := fmt.Sprintf("%d-%s", time.Now().UnixNano(), safe)
		dest := filepath.Join(dir, name)
		out, err := os.Create(dest)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store file"})
			return
		}
		defer out.Close()
		n, _ := io.Copy(out, file)
		url := "/" + filepath.ToSlash(dest)
		att, err := a.Svc.AddAttachment(itemID, cl.UserID, header.Filename, header.Header.Get("Content-Type"), url, n)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, att)
		return
	}

	var req struct {
		Filename    string `json:"filename" binding:"required"`
		URL         string `json:"url" binding:"required"`
		ContentType string `json:"content_type"`
		SizeBytes   int64  `json:"size_bytes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file upload or filename+url required"})
		return
	}
	att, err := a.Svc.AddAttachment(itemID, cl.UserID, req.Filename, req.ContentType, req.URL, req.SizeBytes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, att)
}

// ListAttachments — list attachments for a work item.
func (a *API) ListAttachments(c *gin.Context) {
	itemID, _ := idParam(c, "itemID")
	list, err := a.Svc.ListAttachments(itemID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// DeleteAttachment — remove an attachment.
func (a *API) DeleteAttachment(c *gin.Context) {
	cl := middleware.Claims(c)
	id, _ := idParam(c, "attachmentID")
	if err := a.Svc.DeleteAttachment(id, cl.UserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}
