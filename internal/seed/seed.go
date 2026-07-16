package seed

import (
	"log"
	"time"

	"github.com/agilesprint/scrum-master/internal/auth"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/services"
	"gorm.io/gorm"
)

const demoPassword = "admin123"

func Run(db *gorm.DB) {
	ensureAdmin(db)
	ensureDemoUsers(db)

	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 1 {
		return
	}

	log.Println("Seeding demo data...")

	var admin models.User
	db.Where("email = ?", "admin@agilesprint.dev").First(&admin)

	var sm, po, dev1, dev2 models.User
	db.Where("email = ?", "scrum@agilesprint.dev").First(&sm)
	db.Where("email = ?", "po@agilesprint.dev").First(&po)
	db.Where("email = ?", "dev1@agilesprint.dev").First(&dev1)
	db.Where("email = ?", "dev2@agilesprint.dev").First(&dev2)

	svc := services.New(db)
	org, _ := svc.CreateOrganization("Acme Digital", "Sample multi-team agile organization", admin.ID)
	_, _ = svc.AddOrgMember(org.ID, sm.ID, models.RoleScrumMaster)
	_, _ = svc.AddOrgMember(org.ID, po.ID, models.RoleProductOwner)
	_, _ = svc.AddOrgMember(org.ID, dev1.ID, models.RoleDeveloper)
	_, _ = svc.AddOrgMember(org.ID, dev2.ID, models.RoleDeveloper)

	_, _ = svc.CreateOrganization("Northwind Labs", "R&D portfolio", admin.ID)

	proj, _ := svc.CreateProject(org.ID, "Customer Portal", "PORT", "Rewrite of customer self-service portal", models.BoardScrum, sm.ID, models.RoleScrumMaster)
	_, _ = svc.AddProjectMember(proj.ID, po.ID, models.RoleProductOwner)
	_, _ = svc.AddProjectMember(proj.ID, dev1.ID, models.RoleDeveloper)
	_, _ = svc.AddProjectMember(proj.ID, dev2.ID, models.RoleDeveloper)

	kanban, _ := svc.CreateProject(org.ID, "Platform Ops", "OPS", "Continuous ops and support", models.BoardKanban, sm.ID, models.RoleScrumMaster)
	_, _ = svc.AddProjectMember(kanban.ID, dev1.ID, models.RoleDeveloper)

	start := time.Now().AddDate(0, 0, -7)
	end := time.Now().AddDate(0, 0, 7)

	// Four sprints for the Velocity Chart (Sprint 1 … Sprint 4).
	s1Start, s1End := time.Now().AddDate(0, 0, -56), time.Now().AddDate(0, 0, -43)
	s2Start, s2End := time.Now().AddDate(0, 0, -42), time.Now().AddDate(0, 0, -29)
	s3Start, s3End := time.Now().AddDate(0, 0, -28), time.Now().AddDate(0, 0, -15)

	sprint1 := models.Sprint{
		ProjectID: proj.ID, Name: "Sprint 1", Goal: "Foundation and login flow",
		Status: models.SprintCompleted, StartDate: &s1Start, EndDate: &s1End, Capacity: 30, DurationDays: 14,
	}
	sprint2 := models.Sprint{
		ProjectID: proj.ID, Name: "Sprint 2", Goal: "Registration and password recovery",
		Status: models.SprintCompleted, StartDate: &s2Start, EndDate: &s2End, Capacity: 35, DurationDays: 14,
	}
	sprint3 := models.Sprint{
		ProjectID: proj.ID, Name: "Sprint 3", Goal: "MFA and role management",
		Status: models.SprintCompleted, StartDate: &s3Start, EndDate: &s3End, Capacity: 40, DurationDays: 14,
	}
	sprint4 := models.Sprint{
		ProjectID: proj.ID, Name: "Sprint 4", Goal: "Dashboard and notifications",
		Status: models.SprintPlanned, StartDate: &start, EndDate: &end, Capacity: 45, DurationDays: 14,
	}
	_ = svc.CreateSprint(&sprint1)
	_ = svc.CreateSprint(&sprint2)
	_ = svc.CreateSprint(&sprint3)
	_ = svc.CreateSprint(&sprint4)

	// Example epic: User Management
	epic := models.WorkItem{
		ProjectID: proj.ID, Type: models.TypeEpic, Title: "User Management",
		Description: "Authentication, account recovery, MFA, and role-based access for the platform.",
		Priority:    models.PriorityHighest, ReporterID: po.ID, Status: models.StatusBacklog,
		Labels: "auth,security",
	}
	_ = svc.CreateWorkItem(&epic)
	epicParent := epic.ID

	stories := []models.WorkItem{
		{
			ProjectID: proj.ID, Type: models.TypeStory, Title: "Login",
			Description: "Users can sign in with email and password and receive a JWT session.",
			StoryPoints: 5, Priority: models.PriorityHighest, ReporterID: po.ID,
			ParentID: &epicParent, AssigneeID: &dev1.ID, Labels: "auth,login",
			AcceptanceCriteria: "Given a registered user\nWhen they submit valid credentials\nThen they receive an access token and refresh token\nAnd invalid credentials return 401",
		},
		{
			ProjectID: proj.ID, Type: models.TypeStory, Title: "Registration",
			Description: "New users can create an account with name, email, and password.",
			StoryPoints: 5, Priority: models.PriorityHigh, ReporterID: po.ID,
			ParentID: &epicParent, AssigneeID: &dev1.ID, Labels: "auth,registration",
			AcceptanceCriteria: "Given a unique email and password (≥6 chars)\nWhen the user registers\nThen an account is created\nAnd a verification token is issued\nAnd duplicate emails are rejected",
		},
		{
			ProjectID: proj.ID, Type: models.TypeStory, Title: "Forgot Password",
			Description: "Users can request a reset link and set a new password.",
			StoryPoints: 3, Priority: models.PriorityHigh, ReporterID: po.ID,
			ParentID: &epicParent, AssigneeID: &dev2.ID, Labels: "auth,password",
			AcceptanceCriteria: "Given a registered email\nWhen forgot-password is requested\nThen a reset token valid for 1 hour is created\nWhen reset-password is called with that token\nThen the password is updated and refresh tokens are revoked",
		},
		{
			ProjectID: proj.ID, Type: models.TypeStory, Title: "MFA",
			Description: "Optional TOTP multi-factor authentication for account security.",
			StoryPoints: 8, Priority: models.PriorityMedium, ReporterID: po.ID,
			ParentID: &epicParent, AssigneeID: &dev2.ID, Labels: "auth,mfa,security",
			AcceptanceCriteria: "Given MFA setup returns a secret and otpauth URL\nWhen the user verifies a valid TOTP code\nThen MFA is enabled\nAnd login requires mfa_code when MFA is on",
		},
		{
			ProjectID: proj.ID, Type: models.TypeStory, Title: "Role Management",
			Description: "Assign and manage Scrum Master, Product Owner, and Developer roles on projects.",
			StoryPoints: 5, Priority: models.PriorityHigh, ReporterID: po.ID,
			ParentID: &epicParent, AssigneeID: &dev1.ID, Labels: "auth,roles,rbac",
			AcceptanceCriteria: "Given a project member\nWhen their role is updated to SM/PO/Developer\nThen permissions for that role are enforced on API routes\nAnd Admin can assign Scrum Masters platform-wide",
		},
		// Additional backlog items (not under the epic)
		{ProjectID: proj.ID, Type: models.TypeStory, Title: "Profile settings page", StoryPoints: 5, Priority: models.PriorityMedium, ReporterID: po.ID, AssigneeID: &dev1.ID, Labels: "profile"},
		{ProjectID: proj.ID, Type: models.TypeStory, Title: "In-app notification center", StoryPoints: 8, Priority: models.PriorityHigh, ReporterID: po.ID, AssigneeID: &dev2.ID, Labels: "notifications"},
		{ProjectID: proj.ID, Type: models.TypeBug, Title: "Login redirects to blank page", StoryPoints: 2, Priority: models.PriorityHighest, ReporterID: sm.ID, AssigneeID: &dev1.ID, Labels: "bug,auth,blocked", Blocked: true},
		{ProjectID: proj.ID, Type: models.TypeBug, Title: "Session cookie not cleared on logout", StoryPoints: 1, Priority: models.PriorityMedium, ReporterID: sm.ID, AssigneeID: &dev2.ID, Labels: "bug,auth", Status: models.StatusDone},
		{ProjectID: proj.ID, Type: models.TypeStory, Title: "Export activity CSV", StoryPoints: 3, Priority: models.PriorityLow, ReporterID: po.ID, Labels: "reporting"},
	}
	for i := range stories {
		_ = svc.CreateWorkItem(&stories[i])
	}

	// Completed in Sprint 1: Login
	_, _ = svc.MoveToSprint(stories[0].ID, sprint1.ID, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[0].ID, models.StatusDone, sm.ID)
	// Extra completed points for Sprint 1 velocity
	s1Extra := models.WorkItem{
		ProjectID: proj.ID, Type: models.TypeStory, Title: "Project navigation shell",
		StoryPoints: 5, Priority: models.PriorityMedium, ReporterID: po.ID,
		AssigneeID: &dev1.ID, SprintID: &sprint1.ID, Status: models.StatusDone, Labels: "ui",
	}
	_ = svc.CreateWorkItem(&s1Extra)

	// Completed in Sprint 2: Registration + Forgot Password
	_, _ = svc.MoveToSprint(stories[1].ID, sprint2.ID, sm.ID)
	_, _ = svc.MoveToSprint(stories[2].ID, sprint2.ID, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[1].ID, models.StatusDone, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[2].ID, models.StatusDone, sm.ID)
	s2Extra := models.WorkItem{
		ProjectID: proj.ID, Type: models.TypeStory, Title: "Email verification flow",
		StoryPoints: 5, Priority: models.PriorityMedium, ReporterID: po.ID,
		AssigneeID: &dev2.ID, SprintID: &sprint2.ID, Status: models.StatusDone, Labels: "auth",
	}
	_ = svc.CreateWorkItem(&s2Extra)

	// Completed in Sprint 3: MFA + Role Management (partial)
	_, _ = svc.MoveToSprint(stories[3].ID, sprint3.ID, sm.ID)
	_, _ = svc.MoveToSprint(stories[4].ID, sprint3.ID, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[3].ID, models.StatusDone, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[4].ID, models.StatusDone, sm.ID)

	// Active Sprint 4: notifications + bug + profile
	_, _ = svc.MoveToSprint(stories[5].ID, sprint4.ID, sm.ID)
	_, _ = svc.MoveToSprint(stories[6].ID, sprint4.ID, sm.ID)
	_, _ = svc.MoveToSprint(stories[7].ID, sprint4.ID, sm.ID)
	_, _ = svc.StartSprint(sprint4.ID, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[6].ID, models.StatusInProgress, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[7].ID, models.StatusCodeReview, sm.ID)
	_, _ = svc.UpdateWorkItemStatus(stories[5].ID, models.StatusTesting, sm.ID)

	// Seed a short burndown history so Ideal / Actual / Remaining Work render immediately.
	var activeReload models.Sprint
	db.First(&activeReload, sprint4.ID)
	remaining, total := 0, 0
	db.Model(&models.WorkItem{}).Where("sprint_id = ? AND status != ?", sprint4.ID, models.StatusDone).
		Select("COALESCE(SUM(story_points),0)").Scan(&remaining)
	db.Model(&models.WorkItem{}).Where("sprint_id = ?", sprint4.ID).
		Select("COALESCE(SUM(story_points),0)").Scan(&total)
	for i := 3; i >= 1; i-- {
		day := time.Now().AddDate(0, 0, -i).Truncate(24 * time.Hour)
		simRemaining := remaining + i*2
		if simRemaining > total {
			simRemaining = total
		}
		ideal := float64(total)
		if activeReload.StartDate != nil && activeReload.EndDate != nil {
			totalDays := activeReload.EndDate.Sub(*activeReload.StartDate).Hours() / 24
			if totalDays < 1 {
				totalDays = 1
			}
			elapsed := day.Sub(*activeReload.StartDate).Hours() / 24
			if elapsed < 0 {
				elapsed = 0
			}
			ideal = float64(total) * (1 - elapsed/totalDays)
			if ideal < 0 {
				ideal = 0
			}
		}
		db.Where("sprint_id = ? AND date = ?", sprint4.ID, day).Delete(&models.BurndownPoint{})
		db.Create(&models.BurndownPoint{
			SprintID: sprint4.ID, Date: day,
			RemainingPoints: simRemaining, IdealPoints: ideal,
		})
	}
	_ = svc.SnapshotBurndown(sprint4.ID)

	task := models.WorkItem{
		ProjectID: proj.ID, Type: models.TypeTask, Title: "Wire notification badges to realtime hub",
		StoryPoints: 0, EstimateHours: 4, ReporterID: sm.ID, AssigneeID: &dev2.ID,
		ParentID: &stories[6].ID, SprintID: &sprint4.ID, Status: models.StatusTodo,
	}
	_ = svc.CreateWorkItem(&task)

	// Sample comment on Role Management story
	_, _ = svc.AddComment(stories[4].ID, po.ID, "Acceptance: SM/PO/Dev permissions must match the role matrix in README.")
	_, _ = svc.AddAttachment(stories[0].ID, po.ID, "login-flow.png", "image/png", "https://example.com/docs/login-flow.png", 0)

	for _, title := range []string{"Rotate API keys", "Patch dependency CVEs", "Improve CI cache"} {
		wi := models.WorkItem{
			ProjectID: kanban.ID, Type: models.TypeTask, Title: title,
			ReporterID: sm.ID, AssigneeID: &dev1.ID, Status: models.StatusTodo, Priority: models.PriorityMedium,
		}
		_ = svc.CreateWorkItem(&wi)
	}

	standup := models.DailyStandup{ProjectID: proj.ID, SprintID: &sprint4.ID, Date: time.Now().Truncate(24 * time.Hour), CreatedBy: sm.ID, Notes: "Focus on Sprint 4: Profile, Notifications, Login bug"}
	db.Create(&standup)
	db.Create(&models.StandupUpdate{
		DailyStandupID: standup.ID, UserID: dev1.ID,
		Yesterday: "Finished MFA acceptance in Sprint 3",
		Today:     "Fix login blank-page redirect",
		Blockers:  "",
	})
	db.Create(&models.StandupUpdate{
		DailyStandupID: standup.ID, UserID: dev2.ID,
		Yesterday: "Shipped Role Management checks",
		Today:     "Wire notification center to WebSocket hub",
		Blockers:  "Waiting on QR library approval from security",
	})

	team := models.Team{
		OrganizationID: org.ID, ProjectID: &proj.ID,
		Name: "Portal Delivery", Description: "Core delivery squad for Customer Portal",
		CapacityPoints: 45, CapacityHours: 160,
	}
	_ = svc.CreateTeam(&team)
	_, _ = svc.AddTeamMember(team.ID, sm.ID, models.RoleScrumMaster, 20, 100)
	_, _ = svc.AddTeamMember(team.ID, po.ID, models.RoleProductOwner, 20, 80)
	_, _ = svc.AddTeamMember(team.ID, dev1.ID, models.RoleDeveloper, 40, 100)
	_, _ = svc.AddTeamMember(team.ID, dev2.ID, models.RoleDeveloper, 40, 75)
	leaveStart := time.Now().AddDate(0, 0, 3).Truncate(24 * time.Hour)
	leaveEnd := time.Now().AddDate(0, 0, 5).Truncate(24 * time.Hour)
	_ = svc.AddLeave(&models.LeaveEntry{
		TeamID: team.ID, UserID: dev2.ID, LeaveType: models.LeaveVacation,
		StartDate: leaveStart, EndDate: leaveEnd, Notes: "Family trip",
	})

	svc.Notify(admin.ID, "Admin workspace ready", "You can create organizations, users, teams, and assign Scrum Masters.", "/#/admin")
	svc.Notify(sm.ID, "Welcome to AgileSprint", "Team Module is ready — capacity, availability, and leave calendar.", "/#/projects/1")
	svc.Notify(po.ID, "Sprint 4 started", "Profile, notifications, and bugfix are in progress.", "/#/projects/1")

	log.Printf("Seed complete. Demo login password for admin/scrum/po/dev1/dev2: %s", demoPassword)
}

func ensureAdmin(db *gorm.DB) {
	var admin models.User
	err := db.Where("email = ?", "admin@agilesprint.dev").First(&admin).Error
	hash, _ := auth.HashPassword(demoPassword)
	if err == nil {
		admin.Name = "Alex Admin"
		admin.SystemRole = models.SystemRoleAdmin
		admin.PasswordHash = hash
		admin.EmailVerified = true
		_ = db.Save(&admin).Error
		return
	}
	admin = models.User{
		Email: "admin@agilesprint.dev", Name: "Alex Admin",
		PasswordHash: hash, SystemRole: models.SystemRoleAdmin, EmailVerified: true,
	}
	_ = db.Create(&admin).Error
	log.Printf("Created platform admin: admin@agilesprint.dev / %s", demoPassword)
}

func ensureDemoUsers(db *gorm.DB) {
	hash, _ := auth.HashPassword(demoPassword)
	for _, u := range []models.User{
		{Email: "scrum@agilesprint.dev", Name: "Sam Scrum", PasswordHash: hash, SystemRole: models.SystemRoleMember, EmailVerified: true},
		{Email: "po@agilesprint.dev", Name: "Pat Owner", PasswordHash: hash, SystemRole: models.SystemRoleMember, EmailVerified: true},
		{Email: "dev1@agilesprint.dev", Name: "Dana Dev", PasswordHash: hash, SystemRole: models.SystemRoleMember, EmailVerified: true},
		{Email: "dev2@agilesprint.dev", Name: "Drew Dev", PasswordHash: hash, SystemRole: models.SystemRoleMember, EmailVerified: true},
	} {
		var existing models.User
		if err := db.Where("email = ?", u.Email).First(&existing).Error; err == nil {
			existing.Name = u.Name
			existing.PasswordHash = hash
			existing.SystemRole = u.SystemRole
			existing.EmailVerified = true
			_ = db.Save(&existing).Error
			continue
		}
		_ = db.Create(&u).Error
	}

	// Ensure demo users can open seeded projects after login (same as admin fix).
	ensureDemoProjectMemberships(db)
}

func ensureDemoProjectMemberships(db *gorm.DB) {
	type memberSpec struct {
		email      string
		projectKey string
		role       models.Role
	}
	specs := []memberSpec{
		{email: "admin@agilesprint.dev", projectKey: "PORT", role: models.RoleAdmin},
		{email: "admin@agilesprint.dev", projectKey: "OPS", role: models.RoleAdmin},
		{email: "scrum@agilesprint.dev", projectKey: "PORT", role: models.RoleScrumMaster},
		{email: "scrum@agilesprint.dev", projectKey: "OPS", role: models.RoleScrumMaster},
		{email: "po@agilesprint.dev", projectKey: "PORT", role: models.RoleProductOwner},
		{email: "dev1@agilesprint.dev", projectKey: "PORT", role: models.RoleDeveloper},
		{email: "dev1@agilesprint.dev", projectKey: "OPS", role: models.RoleDeveloper},
		{email: "dev2@agilesprint.dev", projectKey: "PORT", role: models.RoleDeveloper},
	}
	for _, spec := range specs {
		var user models.User
		if err := db.Where("email = ?", spec.email).First(&user).Error; err != nil {
			continue
		}
		var project models.Project
		if err := db.Where("`key` = ?", spec.projectKey).First(&project).Error; err != nil {
			continue
		}
		var m models.ProjectMember
		if err := db.Where("project_id = ? AND user_id = ?", project.ID, user.ID).First(&m).Error; err != nil {
			_ = db.Create(&models.ProjectMember{
				ProjectID: project.ID, UserID: user.ID, Role: spec.role,
			}).Error
			continue
		}
		if m.Role != spec.role {
			m.Role = spec.role
			_ = db.Save(&m).Error
		}
	}
}
