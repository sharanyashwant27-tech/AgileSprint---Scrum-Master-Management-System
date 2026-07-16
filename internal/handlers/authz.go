package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

const projectRoleKey = "project_role"

// resolveProjectID inspects the route params and resolves the owning project ID
// for the request, looking through sprints/work-items/standups/retros as needed.
func (a *API) resolveProjectID(c *gin.Context) (uint, bool) {
	if v := c.Param("projectID"); v != "" {
		if id, err := parseUint(v); err == nil {
			return id, true
		}
	}
	if v := c.Param("sprintID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfSprint(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("itemID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfWorkItem(id); err == nil {
				return pid, true
			}
		}
	}
	// Clean REST aliases use :id for story/task resources.
	if v := c.Param("id"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfWorkItem(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("standupID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfStandup(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("retroID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfRetro(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("retroItemID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfRetroItem(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("teamID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfTeam(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("teamMemberID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfTeamMember(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("leaveID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfLeave(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("memberID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfProjectMember(id); err == nil {
				return pid, true
			}
		}
	}
	if v := c.Param("attachmentID"); v != "" {
		if id, err := parseUint(v); err == nil {
			if pid, err := a.Svc.ProjectIDOfAttachment(id); err == nil {
				return pid, true
			}
		}
	}
	// Clean REST routes may pass project via query or header.
	if v := c.Query("project_id"); v != "" {
		if id, err := parseUint(v); err == nil && id > 0 {
			return id, true
		}
	}
	if v := c.GetHeader("X-Project-ID"); v != "" {
		if id, err := parseUint(v); err == nil && id > 0 {
			return id, true
		}
	}
	// Peek JSON body for project_id / sprint_id without consuming the stream.
	if c.Request.Body != nil && (c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPatch) {
		body, err := io.ReadAll(c.Request.Body)
		if err == nil {
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			if len(body) > 0 {
				var peek struct {
					ProjectID uint `json:"project_id"`
					SprintID  uint `json:"sprint_id"`
				}
				if json.Unmarshal(body, &peek) == nil {
					if peek.ProjectID > 0 {
						return peek.ProjectID, true
					}
					if peek.SprintID > 0 {
						if pid, err := a.Svc.ProjectIDOfSprint(peek.SprintID); err == nil {
							return pid, true
						}
					}
				}
			}
		}
	}
	return 0, false
}

// projectRole resolves and stores the caller's role for the target project.
// Platform admins are always treated as project admins. It aborts if the caller
// is not a member of the project.
func (a *API) projectRole() gin.HandlerFunc {
	return func(c *gin.Context) {
		cl := middleware.Claims(c)
		if cl == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if cl.SystemRole == models.SystemRoleAdmin {
			c.Set(projectRoleKey, models.RoleAdmin)
			c.Next()
			return
		}
		pid, ok := a.resolveProjectID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "could not resolve project"})
			return
		}
		role, err := a.Svc.UserProjectRole(cl.UserID, pid)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you are not a member of this project"})
			return
		}
		c.Set(projectRoleKey, role)
		c.Next()
	}
}

// requireProjectRoles ensures the caller holds one of the allowed project roles.
// It must run after projectRole(). Platform admins always pass.
func requireProjectRoles(allowed ...models.Role) gin.HandlerFunc {
	set := make(map[models.Role]struct{}, len(allowed))
	for _, r := range allowed {
		set[r] = struct{}{}
	}
	return func(c *gin.Context) {
		v, ok := c.Get(projectRoleKey)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		role, _ := v.(models.Role)
		if role == models.RoleAdmin {
			c.Next()
			return
		}
		if _, ok := set[role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":          "your project role does not permit this action",
				"required_roles": allowed,
				"your_role":      role,
			})
			return
		}
		c.Next()
	}
}

// projectRoleOf returns the resolved project role stored on the context.
func projectRoleOf(c *gin.Context) models.Role {
	if v, ok := c.Get(projectRoleKey); ok {
		if r, ok := v.(models.Role); ok {
			return r
		}
	}
	return ""
}
