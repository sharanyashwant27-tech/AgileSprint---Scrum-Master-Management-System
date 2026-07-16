package handlers

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (a *API) Router(staticDir, docsDir string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(), middleware.MetricsMiddleware())

	r.GET("/health", a.Health)
	r.GET("/metrics", middleware.MetricsHandler)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/openapi.json")))
	r.StaticFile("/openapi.json", filepath.Join(docsDir, "openapi.json"))

	// Role shortcuts for readability. Developers are handled implicitly as any
	// authenticated project member (projectRole without a role restriction).
	sm := models.RoleScrumMaster
	po := models.RoleProductOwner

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", a.Register)
		v1.POST("/auth/login", a.Login)
		v1.POST("/auth/refresh", a.Refresh)
		v1.POST("/auth/forgot-password", a.ForgotPassword)
		v1.POST("/auth/reset-password", a.ResetPassword)
		v1.GET("/auth/verify-email", a.VerifyEmail)

		// Clean REST aliases (also available under /auth/* and nested project paths).
		v1.POST("/register", a.Register)
		v1.POST("/login", a.Login)

		auth := v1.Group("")
		auth.Use(middleware.Auth(a.Secret))
		{
			auth.GET("/auth/me", a.Me)
			auth.POST("/auth/logout", a.Logout)
			auth.POST("/auth/change-password", a.ChangePassword)
			auth.POST("/auth/verify-email/resend", a.ResendVerification)
			auth.POST("/auth/mfa/setup", a.MFASetup)
			auth.POST("/auth/mfa/enable", a.MFAEnable)
			auth.POST("/auth/mfa/disable", a.MFADisable)
			auth.GET("/ws", a.WS)

			auth.GET("/users", a.SearchUsers)
			auth.GET("/search", a.GlobalSearch)
			auth.GET("/my/work-items", a.MyWorkItems)

			// Clean REST surface
			auth.GET("/dashboard", a.Dashboard)
			auth.GET("/projects", a.ListProjects)
			auth.POST("/projects", a.RESTCreateProject)
			auth.GET("/backlog", a.RESTBacklog)
			auth.POST("/story", a.projectRole(), requireProjectRoles(po, sm), a.RESTCreateStory)
			auth.PUT("/story/:id", a.projectRole(), requireProjectRoles(po, sm), a.RESTUpdateStory)
			auth.DELETE("/story/:id", a.projectRole(), requireProjectRoles(po, sm), a.RESTDeleteStory)
			auth.POST("/sprint", a.projectRole(), requireProjectRoles(sm), a.RESTCreateSprint)
			auth.GET("/board", a.RESTBoard)
			auth.POST("/task", a.projectRole(), requireProjectRoles(po, sm), a.RESTCreateTask)
			auth.PUT("/task/:id", a.projectRole(), requireProjectRoles(po, sm), a.RESTUpdateTask)
			auth.POST("/standup", a.projectRole(), requireProjectRoles(sm), a.RESTCreateStandup)
			auth.POST("/retro", a.projectRole(), requireProjectRoles(sm), a.RESTCreateRetro)
			auth.GET("/reports", a.RESTReports)

			auth.GET("/organizations", a.ListOrganizations)
			auth.POST("/organizations", a.CreateOrganization)
			auth.GET("/organizations/:orgID", a.GetOrganization)
			auth.POST("/organizations/:orgID/members", a.AddOrgMember)
			auth.POST("/organizations/:orgID/projects", a.CreateProject)
			auth.GET("/organizations/:orgID/projects", a.ListProjects)

			auth.GET("/projects/:projectID", a.GetProject)
			auth.PATCH("/projects/:projectID", a.projectRole(), requireProjectRoles(sm), a.UpdateProject)
			auth.POST("/projects/:projectID/archive", a.projectRole(), requireProjectRoles(sm), a.ArchiveProject)
			auth.POST("/projects/:projectID/unarchive", a.projectRole(), requireProjectRoles(sm), a.UnarchiveProject)
			// Scrum Master manages the team roster, SM and PO roles.
			auth.POST("/projects/:projectID/members", a.projectRole(), requireProjectRoles(sm), a.AddProjectMember)
			auth.GET("/projects/:projectID/members", a.ListProjectMembers)
			auth.PATCH("/project-members/:memberID", a.projectRole(), requireProjectRoles(sm), a.UpdateProjectMember)
			auth.DELETE("/project-members/:memberID", a.projectRole(), requireProjectRoles(sm), a.RemoveProjectMember)
			auth.POST("/projects/:projectID/scrum-masters", a.projectRole(), requireProjectRoles(sm), a.AssignScrumMaster)
			auth.POST("/projects/:projectID/product-owners", a.projectRole(), requireProjectRoles(sm), a.AssignProductOwner)

			// Team module: create team, assign members, capacity, availability, leave.
			auth.POST("/projects/:projectID/teams", a.projectRole(), requireProjectRoles(sm), a.CreateTeam)
			auth.GET("/projects/:projectID/teams", a.ListTeams)
			auth.GET("/teams/:teamID", a.projectRole(), a.GetTeam)
			auth.PATCH("/teams/:teamID", a.projectRole(), requireProjectRoles(sm), a.UpdateTeam)
			auth.DELETE("/teams/:teamID", a.projectRole(), requireProjectRoles(sm), a.DeleteTeam)
			auth.POST("/teams/:teamID/members", a.projectRole(), requireProjectRoles(sm), a.AddTeamMember)
			auth.PATCH("/team-members/:teamMemberID", a.projectRole(), requireProjectRoles(sm), a.UpdateTeamMemberHandler)
			auth.DELETE("/team-members/:teamMemberID", a.projectRole(), requireProjectRoles(sm), a.RemoveTeamMemberHandler)
			auth.GET("/teams/:teamID/capacity", a.projectRole(), a.TeamCapacity)
			auth.GET("/teams/:teamID/availability", a.projectRole(), a.TeamAvailability)
			auth.GET("/teams/:teamID/leaves", a.projectRole(), a.ListLeaves)
			auth.POST("/teams/:teamID/leaves", a.projectRole(), requireProjectRoles(sm), a.AddLeave)
			auth.DELETE("/leaves/:leaveID", a.projectRole(), requireProjectRoles(sm), a.DeleteLeave)

			// Scrum Master: sprint planning & creation.
			auth.POST("/projects/:projectID/sprints", a.projectRole(), requireProjectRoles(sm), a.CreateSprint)
			auth.GET("/projects/:projectID/sprints", a.ListSprints)
			auth.GET("/sprints/:sprintID", a.GetSprint)
			auth.POST("/sprints/:sprintID/start", a.projectRole(), requireProjectRoles(sm), a.StartSprint)
			auth.POST("/sprints/:sprintID/complete", a.projectRole(), requireProjectRoles(sm), a.CompleteSprint)
			auth.POST("/sprints/:sprintID/cancel", a.projectRole(), requireProjectRoles(sm), a.CancelSprint)
			// Product Owner (or Scrum Master): sprint goal.
			auth.PATCH("/sprints/:sprintID/goal", a.projectRole(), requireProjectRoles(po, sm), a.SetSprintGoal)
			auth.GET("/sprints/:sprintID/backlog", a.SprintBacklog)

			// Product Owner (or Scrum Master): create/prioritize the backlog.
			auth.POST("/projects/:projectID/work-items", a.projectRole(), requireProjectRoles(po, sm), a.CreateWorkItem)
			auth.GET("/projects/:projectID/work-items", a.ListWorkItems)
			auth.GET("/projects/:projectID/backlog", a.ProductBacklog)
			auth.GET("/projects/:projectID/board", a.Board)
			auth.GET("/work-items/:itemID", a.GetWorkItem)
			auth.PATCH("/work-items/:itemID", a.projectRole(), requireProjectRoles(po, sm), a.UpdateWorkItem)
			auth.DELETE("/work-items/:itemID", a.projectRole(), requireProjectRoles(po, sm), a.DeleteWorkItem)
			// Any project member can move/update task status on the board.
			auth.PATCH("/work-items/:itemID/status", a.projectRole(), a.UpdateWorkItemStatus)
			// Scrum Master: assign stories & move to sprint.
			auth.POST("/work-items/:itemID/assign", a.projectRole(), requireProjectRoles(sm), a.AssignWorkItem)
			auth.POST("/work-items/:itemID/move-to-sprint", a.projectRole(), requireProjectRoles(sm), a.MoveToSprint)
			// Product Owner: accept stories.
			auth.POST("/work-items/:itemID/accept", a.projectRole(), requireProjectRoles(po), a.AcceptWorkItem)
			// Developer: log work & complete stories.
			auth.POST("/work-items/:itemID/worklogs", a.projectRole(), a.LogWork)
			auth.GET("/work-items/:itemID/worklogs", a.projectRole(), a.ListWorkLogs)
			auth.POST("/work-items/:itemID/complete", a.projectRole(), a.CompleteWorkItem)
			auth.POST("/work-items/:itemID/comments", a.projectRole(), a.AddComment)
			auth.GET("/work-items/:itemID/comments", a.projectRole(), a.ListComments)
			auth.POST("/work-items/:itemID/attachments", a.projectRole(), a.AddAttachment)
			auth.GET("/work-items/:itemID/attachments", a.projectRole(), a.ListAttachments)
			auth.DELETE("/attachments/:attachmentID", a.projectRole(), a.DeleteAttachment)

			auth.GET("/sprints/:sprintID/burndown", a.Burndown)
			auth.GET("/projects/:projectID/velocity", a.Velocity)
			auth.GET("/projects/:projectID/report", a.ProjectReport)
			auth.GET("/projects/:projectID/reports/generate", a.GenerateReports)
			auth.GET("/projects/:projectID/activity", a.Activity)
			auth.GET("/projects/:projectID/audit-logs", a.AuditLogs)
			auth.GET("/projects/:projectID/timeline", a.ActivityTimeline)
			auth.GET("/projects/:projectID/health", a.SprintHealth)
			auth.GET("/projects/:projectID/ai/summary", a.AISprintSummary)
			auth.POST("/projects/:projectID/ai/estimate", a.AIEstimateStory)
			auth.GET("/projects/:projectID/ai/risks", a.AIRiskDetection)
			auth.GET("/projects/:projectID/calendar", a.ProjectCalendar)
			auth.GET("/projects/:projectID/calendar.ics", a.ProjectCalendarICS)
			auth.GET("/projects/:projectID/integrations", a.GetIntegrations)
			auth.PUT("/projects/:projectID/integrations", a.projectRole(), requireProjectRoles(sm), a.SaveIntegrations)
			auth.GET("/projects/:projectID/export.csv", a.ExportCSV)
			auth.GET("/projects/:projectID/export.pdf", a.ExportPDF)
			auth.GET("/rbac", a.ListRBAC)
			auth.GET("/me/permissions", a.MyPermissions)

			// Scrum Master runs the ceremonies; any member contributes updates.
			auth.POST("/projects/:projectID/standups", a.projectRole(), requireProjectRoles(sm), a.CreateStandup)
			auth.GET("/projects/:projectID/standups", a.ListStandups)
			auth.POST("/standups/:standupID/updates", a.projectRole(), a.AddStandupUpdate)

			auth.POST("/sprints/:sprintID/review", a.projectRole(), requireProjectRoles(sm, po), a.SaveReview)
			auth.PUT("/sprints/:sprintID/review", a.projectRole(), requireProjectRoles(sm, po), a.SaveReview)
			auth.GET("/sprints/:sprintID/review", a.GetReview)
			auth.POST("/sprints/:sprintID/retro", a.projectRole(), requireProjectRoles(sm), a.CreateRetro)
			auth.GET("/sprints/:sprintID/retro", a.GetRetro)
			auth.POST("/retros/:retroID/items", a.projectRole(), a.AddRetroItem)
			auth.PATCH("/retro-items/:retroItemID", a.projectRole(), a.UpdateRetroItem)
			auth.DELETE("/retro-items/:retroItemID", a.projectRole(), requireProjectRoles(sm), a.DeleteRetroItem)

			auth.GET("/notifications", a.ListNotifications)
			auth.POST("/notifications/:notifID/read", a.MarkNotificationRead)
			auth.POST("/notifications/read-all", a.MarkAllNotificationsRead)

			// Admin-only capabilities
			admin := auth.Group("/admin")
			admin.Use(middleware.RequireAdmin())
			{
				admin.POST("/organizations", a.AdminCreateOrganization)
				admin.GET("/organizations", a.AdminListOrganizations)
				admin.GET("/organizations/:orgID/members", a.AdminListOrgMembers)
				admin.PATCH("/org-members/:memberID", a.AdminUpdateOrgMember)
				admin.DELETE("/org-members/:memberID", a.AdminRemoveOrgMember)

				admin.POST("/users", a.AdminCreateUser)
				admin.GET("/users", a.AdminListUsers)

				admin.POST("/projects/:projectID/members", a.AddProjectMember)
				admin.PATCH("/project-members/:memberID", a.AdminUpdateProjectMember)
				admin.DELETE("/project-members/:memberID", a.AdminRemoveProjectMember)
				admin.POST("/projects/:projectID/scrum-masters", a.AdminAssignScrumMaster)

				admin.GET("/reports", a.AdminReport)
			}
		}
	}

	r.Static("/static", staticDir)
	r.Static("/uploads", "uploads")
	r.NoRoute(func(c *gin.Context) {
		index := filepath.Join(staticDir, "templates", "index.html")
		if _, err := os.Stat(index); err == nil {
			c.File(index)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	return r
}
