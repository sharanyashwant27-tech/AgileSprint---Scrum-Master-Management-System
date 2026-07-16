package models

// SeedRolesAndPermissions upserts the standard RBAC catalog.
// Called from database.Connect after migrate.
func DefaultRoles() []RoleDef {
	return []RoleDef{
		{Code: string(RoleAdmin), Name: "Admin", Description: "Full platform and project control"},
		{Code: string(RoleScrumMaster), Name: "Scrum Master", Description: "Facilitates sprints, ceremonies, and team"},
		{Code: string(RoleProductOwner), Name: "Product Owner", Description: "Owns backlog, stories, and acceptance"},
		{Code: string(RoleDeveloper), Name: "Developer", Description: "Implements tasks and updates board status"},
	}
}

func DefaultPermissions() []Permission {
	return []Permission{
		{Code: "project.manage", Name: "Manage Project", Description: "Update and archive projects"},
		{Code: "team.manage", Name: "Manage Team", Description: "Add/remove members and roles"},
		{Code: "backlog.manage", Name: "Manage Backlog", Description: "Create and prioritize stories/tasks"},
		{Code: "sprint.manage", Name: "Manage Sprints", Description: "Create, start, and complete sprints"},
		{Code: "board.update", Name: "Update Board", Description: "Move cards across board columns"},
		{Code: "standup.manage", Name: "Manage Standups", Description: "Create daily standups"},
		{Code: "retro.manage", Name: "Manage Retrospectives", Description: "Run sprint retrospectives"},
		{Code: "review.manage", Name: "Manage Reviews", Description: "Run sprint reviews"},
		{Code: "reports.view", Name: "View Reports", Description: "Access project reports and charts"},
		{Code: "audit.view", Name: "View Audit Logs", Description: "Read audit trail"},
	}
}

// DefaultRolePermissionCodes maps role code → permission codes.
func DefaultRolePermissionCodes() map[string][]string {
	all := []string{
		"project.manage", "team.manage", "backlog.manage", "sprint.manage",
		"board.update", "standup.manage", "retro.manage", "review.manage",
		"reports.view", "audit.view",
	}
	return map[string][]string{
		string(RoleAdmin):        all,
		string(RoleScrumMaster):  {"project.manage", "team.manage", "backlog.manage", "sprint.manage", "board.update", "standup.manage", "retro.manage", "review.manage", "reports.view", "audit.view"},
		string(RoleProductOwner): {"backlog.manage", "board.update", "review.manage", "reports.view"},
		string(RoleDeveloper):    {"board.update", "reports.view"},
	}
}
