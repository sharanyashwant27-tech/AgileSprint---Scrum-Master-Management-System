package models

import "time"

// RoleDef is a named RBAC role (table: roles).
type RoleDef struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"uniqueIndex;size:40;not null" json:"code"`
	Name        string    `gorm:"size:80;not null" json:"name"`
	Description string    `gorm:"size:500" json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (RoleDef) TableName() string { return "roles" }

// Permission is a named capability (table: permissions).
type Permission struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"uniqueIndex;size:80;not null" json:"code"`
	Name        string    `gorm:"size:120;not null" json:"name"`
	Description string    `gorm:"size:500" json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission links roles ↔ permissions.
type RolePermission struct {
	ID           uint `gorm:"primaryKey" json:"id"`
	RoleID       uint `gorm:"uniqueIndex:idx_role_perm;not null" json:"role_id"`
	PermissionID uint `gorm:"uniqueIndex:idx_role_perm;not null" json:"permission_id"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// TypedWorkFields is the shared column set projected into epics/stories/tasks/bugs.
// Primary key matches work_items.id for easy sync.
type TypedWorkFields struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	ProjectID          uint           `gorm:"index;not null" json:"project_id"`
	SprintID           *uint          `gorm:"index" json:"sprint_id,omitempty"`
	ParentID           *uint          `gorm:"index" json:"parent_id,omitempty"`
	Key                string         `gorm:"size:30;index" json:"key"`
	Title              string         `gorm:"size:300;not null" json:"title"`
	Description        string         `gorm:"type:text" json:"description,omitempty"`
	Status             WorkItemStatus `gorm:"size:30;default:backlog;index" json:"status"`
	Priority           Priority       `gorm:"size:20;default:medium" json:"priority"`
	StoryPoints        int            `gorm:"default:0" json:"story_points"`
	EstimateHours      float64        `gorm:"default:0" json:"estimate_hours"`
	RemainingHours     float64        `gorm:"default:0" json:"remaining_hours"`
	LoggedHours        float64        `gorm:"default:0" json:"logged_hours"`
	AssigneeID         *uint          `gorm:"index" json:"assignee_id,omitempty"`
	ReporterID         uint           `gorm:"index" json:"reporter_id"`
	OrderIndex         int            `gorm:"default:0" json:"order_index"`
	Labels             string         `gorm:"size:500" json:"labels,omitempty"`
	AcceptanceCriteria string         `gorm:"type:text" json:"acceptance_criteria,omitempty"`
	Accepted           bool           `gorm:"default:false" json:"accepted"`
	Blocked            bool           `gorm:"default:false;index" json:"blocked"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

type Epic struct {
	TypedWorkFields
}

func (Epic) TableName() string { return "epics" }

type Story struct {
	TypedWorkFields
}

func (Story) TableName() string { return "stories" }

// TaskRow maps to the tasks table (named to avoid clashing with other Task types).
type TaskRow struct {
	TypedWorkFields
}

func (TaskRow) TableName() string { return "tasks" }

type Bug struct {
	TypedWorkFields
}

func (Bug) TableName() string { return "bugs" }

// SprintTask is the sprint ↔ work-item assignment (table: sprint_tasks).
type SprintTask struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	SprintID   uint      `gorm:"uniqueIndex:idx_sprint_work;not null;index" json:"sprint_id"`
	WorkItemID uint      `gorm:"uniqueIndex:idx_sprint_work;not null;index" json:"work_item_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (SprintTask) TableName() string { return "sprint_tasks" }

// ---- Canonical table names for ceremony / audit entities ----

func (DailyStandup) TableName() string { return "standups" }

func (SprintReview) TableName() string { return "reviews" }

func (SprintRetrospective) TableName() string { return "retrospectives" }

func (ActivityLog) TableName() string { return "audit_logs" }
