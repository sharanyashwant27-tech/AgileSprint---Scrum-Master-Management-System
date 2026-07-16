package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin        Role = "admin"
	RoleScrumMaster  Role = "scrum_master"
	RoleProductOwner Role = "product_owner"
	RoleDeveloper    Role = "developer"
)

// SystemRole is the platform-level role (not org/project membership).
type SystemRole string

const (
	SystemRoleAdmin  SystemRole = "admin"
	SystemRoleMember SystemRole = "member"
)

type WorkItemType string

const (
	TypeEpic  WorkItemType = "epic"
	TypeStory WorkItemType = "story"
	TypeTask  WorkItemType = "task"
	TypeBug   WorkItemType = "bug"
)

type WorkItemStatus string

const (
	StatusBacklog    WorkItemStatus = "backlog"
	StatusTodo       WorkItemStatus = "todo"
	StatusInProgress WorkItemStatus = "in_progress"
	StatusCodeReview WorkItemStatus = "code_review"
	StatusTesting    WorkItemStatus = "testing"
	StatusDone       WorkItemStatus = "done"
	// Legacy statuses kept for migration / reporting compatibility.
	StatusInReview WorkItemStatus = "in_review"
	StatusBlocked  WorkItemStatus = "blocked"
)

// BoardColumns is the ordered sprint-board workflow.
var BoardColumns = []WorkItemStatus{
	StatusBacklog,
	StatusTodo,
	StatusInProgress,
	StatusCodeReview,
	StatusTesting,
	StatusDone,
}

// NormalizeStatus maps legacy statuses onto the current board workflow.
func NormalizeStatus(s WorkItemStatus) WorkItemStatus {
	switch s {
	case StatusInReview:
		return StatusCodeReview
	case StatusBlocked:
		return StatusInProgress
	default:
		return s
	}
}

type Priority string

const (
	PriorityLowest  Priority = "lowest"
	PriorityLow     Priority = "low"
	PriorityMedium  Priority = "medium"
	PriorityHigh    Priority = "high"
	PriorityHighest Priority = "highest"
)

type SprintStatus string

const (
	SprintPlanned   SprintStatus = "planned"
	SprintActive    SprintStatus = "active"
	SprintCompleted SprintStatus = "completed"
	SprintCancelled SprintStatus = "cancelled"
)

type BoardType string

const (
	BoardScrum  BoardType = "scrum"
	BoardKanban BoardType = "kanban"
)

type User struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	Email             string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash      string         `gorm:"not null" json:"-"`
	Name              string         `gorm:"size:120;not null" json:"name"`
	SystemRole        SystemRole     `gorm:"size:20;not null;default:member;index" json:"system_role"`
	AvatarURL         string         `gorm:"size:512" json:"avatar_url,omitempty"`
	EmailVerified     bool           `gorm:"default:false" json:"email_verified"`
	VerifyToken       string         `gorm:"size:64;index" json:"-"`
	ResetToken        string         `gorm:"size:64;index" json:"-"`
	ResetTokenExpires *time.Time     `json:"-"`
	MFAEnabled        bool           `gorm:"default:false" json:"mfa_enabled"`
	MFASecret         string         `gorm:"size:64" json:"-"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u User) IsAdmin() bool {
	return u.SystemRole == SystemRoleAdmin
}

// RefreshToken is a persisted, revocable long-lived token.
type RefreshToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	Token     string     `gorm:"uniqueIndex;size:128;not null" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type Organization struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:200;not null" json:"name"`
	Slug        string         `gorm:"uniqueIndex;size:100;not null" json:"slug"`
	Description string         `gorm:"size:1000" json:"description,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Members     []OrgMember    `json:"members,omitempty"`
	Projects    []Project      `json:"projects,omitempty"`
}

type OrgMember struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	OrganizationID uint          `gorm:"index;not null" json:"organization_id"`
	UserID         uint          `gorm:"index;not null" json:"user_id"`
	Role           Role          `gorm:"size:40;not null" json:"role"`
	CreatedAt      time.Time     `json:"created_at"`
	User           *User         `json:"user,omitempty"`
	Organization   *Organization `json:"organization,omitempty"`
}

type Project struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	OrganizationID uint            `gorm:"index;not null" json:"organization_id"`
	Name           string          `gorm:"size:200;not null" json:"name"`
	Key            string          `gorm:"size:10;not null;index" json:"key"`
	Description    string          `gorm:"size:2000" json:"description,omitempty"`
	BoardType      BoardType       `gorm:"size:20;default:scrum" json:"board_type"`
	ArchivedAt     *time.Time      `json:"archived_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
	Members        []ProjectMember `json:"members,omitempty"`
	Sprints        []Sprint        `json:"sprints,omitempty"`
}

func (p Project) IsArchived() bool {
	return p.ArchivedAt != nil
}

type ProjectMember struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProjectID uint      `gorm:"index;not null" json:"project_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Role      Role      `gorm:"size:40;not null" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	User      *User     `json:"user,omitempty"`
	Project   *Project  `json:"project,omitempty"`
}

// Team is a named group used for capacity planning and leave tracking.
type Team struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	OrganizationID uint           `gorm:"index;not null" json:"organization_id"`
	ProjectID      *uint          `gorm:"index" json:"project_id,omitempty"`
	Name           string         `gorm:"size:120;not null" json:"name"`
	Description    string         `gorm:"size:1000" json:"description,omitempty"`
	CapacityPoints int            `gorm:"default:0" json:"capacity_points"` // sprint planning target
	CapacityHours  float64        `gorm:"default:0" json:"capacity_hours"`  // hours per sprint
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	Members        []TeamMember   `json:"members,omitempty"`
	Leaves         []LeaveEntry   `json:"leaves,omitempty"`
}

type TeamMember struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TeamID          uint      `gorm:"index;not null" json:"team_id"`
	UserID          uint      `gorm:"index;not null" json:"user_id"`
	Role            Role      `gorm:"size:40;default:developer" json:"role"`
	CapacityHours   float64   `gorm:"default:40" json:"capacity_hours"`    // hours available per sprint
	AvailabilityPct int       `gorm:"default:100" json:"availability_pct"` // 0–100
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	User            *User     `json:"user,omitempty"`
	Team            *Team     `json:"team,omitempty"`
}

type LeaveType string

const (
	LeaveVacation LeaveType = "vacation"
	LeaveSick     LeaveType = "sick"
	LeaveHoliday  LeaveType = "holiday"
	LeaveOther    LeaveType = "other"
)

type LeaveEntry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TeamID    uint      `gorm:"index;not null" json:"team_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	LeaveType LeaveType `gorm:"size:30;default:vacation" json:"leave_type"`
	StartDate time.Time `gorm:"index;not null" json:"start_date"`
	EndDate   time.Time `gorm:"index;not null" json:"end_date"`
	Notes     string    `gorm:"size:500" json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	User      *User     `json:"user,omitempty"`
	Team      *Team     `json:"team,omitempty"`
}

type Sprint struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ProjectID    uint           `gorm:"index;not null" json:"project_id"`
	Name         string         `gorm:"size:120;not null" json:"name"`
	Goal         string         `gorm:"size:1000" json:"goal,omitempty"`
	Status       SprintStatus   `gorm:"size:20;default:planned" json:"status"`
	DurationDays int            `gorm:"default:14" json:"duration_days"`
	StartDate    *time.Time     `json:"start_date,omitempty"`
	EndDate      *time.Time     `json:"end_date,omitempty"`
	Capacity     int            `gorm:"default:0" json:"capacity"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	WorkItems    []WorkItem     `json:"work_items,omitempty"`
	Members      []SprintMember `json:"members,omitempty"`
}

type SprintMember struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SprintID  uint      `gorm:"index;not null" json:"sprint_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Capacity  int       `gorm:"default:0" json:"capacity"`
	CreatedAt time.Time `json:"created_at"`
	User      *User     `json:"user,omitempty"`
	Sprint    *Sprint   `json:"sprint,omitempty"`
}

type WorkItem struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	ProjectID          uint           `gorm:"index;not null" json:"project_id"`
	SprintID           *uint          `gorm:"index" json:"sprint_id,omitempty"`
	ParentID           *uint          `gorm:"index" json:"parent_id,omitempty"` // epic -> story, story -> task
	Type               WorkItemType   `gorm:"size:20;not null;index" json:"type"`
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
	AcceptedByID       *uint          `json:"accepted_by_id,omitempty"`
	AcceptedAt         *time.Time     `json:"accepted_at,omitempty"`
	Blocked            bool           `gorm:"default:false;index" json:"blocked"`
	StartedAt          *time.Time     `json:"started_at,omitempty"`
	CompletedAt        *time.Time     `json:"completed_at,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	Assignee           *User          `json:"assignee,omitempty"`
	Reporter           *User          `json:"reporter,omitempty"`
	Sprint             *Sprint        `json:"sprint,omitempty"`
	Children           []WorkItem     `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Comments           []Comment      `json:"comments,omitempty"`
	Attachments        []Attachment   `json:"attachments,omitempty"`
}

// Comment is a discussion note on a work item.
type Comment struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	WorkItemID uint      `gorm:"index;not null" json:"work_item_id"`
	AuthorID   uint      `gorm:"index;not null" json:"author_id"`
	Body       string    `gorm:"type:text;not null" json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Author     *User     `json:"author,omitempty"`
}

// Attachment metadata for a file linked to a work item.
type Attachment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	WorkItemID  uint      `gorm:"index;not null" json:"work_item_id"`
	UploadedBy  uint      `gorm:"index;not null" json:"uploaded_by"`
	Filename    string    `gorm:"size:255;not null" json:"filename"`
	ContentType string    `gorm:"size:120" json:"content_type,omitempty"`
	SizeBytes   int64     `json:"size_bytes"`
	URL         string    `gorm:"size:1000;not null" json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	Uploader    *User     `gorm:"foreignKey:UploadedBy" json:"uploader,omitempty"`
}

// WorkLog records developer time logged against a work item.
type WorkLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	WorkItemID  uint      `gorm:"index;not null" json:"work_item_id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	Hours       float64   `gorm:"not null" json:"hours"`
	Description string    `gorm:"size:1000" json:"description,omitempty"`
	LoggedAt    time.Time `json:"logged_at"`
	CreatedAt   time.Time `json:"created_at"`
	User        *User     `json:"user,omitempty"`
}

type BurndownPoint struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	SprintID        uint      `gorm:"index;not null" json:"sprint_id"`
	Date            time.Time `gorm:"index;not null" json:"date"`
	RemainingPoints int       `json:"remaining_points"`
	IdealPoints     float64   `json:"ideal_points"`
	CreatedAt       time.Time `json:"created_at"`
}

type DailyStandup struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	ProjectID uint            `gorm:"index;not null" json:"project_id"`
	SprintID  *uint           `gorm:"index" json:"sprint_id,omitempty"`
	Date      time.Time       `gorm:"index;not null" json:"date"`
	Notes     string          `gorm:"size:2000" json:"notes,omitempty"`
	CreatedBy uint            `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
	Updates   []StandupUpdate `json:"updates,omitempty"`
}

type StandupUpdate struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	DailyStandupID uint      `gorm:"index;not null" json:"daily_standup_id"`
	UserID         uint      `gorm:"index;not null" json:"user_id"`
	Yesterday      string    `gorm:"size:2000" json:"yesterday"`
	Today          string    `gorm:"size:2000" json:"today"`
	Blockers       string    `gorm:"size:2000" json:"blockers,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	User           *User     `json:"user,omitempty"`
}

type SprintReview struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	SprintID            uint      `gorm:"uniqueIndex;not null" json:"sprint_id"`
	Summary             string    `gorm:"type:text" json:"summary"`
	DemoNotes           string    `gorm:"type:text" json:"demo_notes,omitempty"`
	StakeholderFeedback string    `gorm:"type:text" json:"stakeholder_feedback,omitempty"`
	AcceptedItems       int       `json:"accepted_items"`
	RejectedItems       int       `json:"rejected_items"`
	HeldAt              time.Time `json:"held_at"`
	CreatedBy           uint      `json:"created_by"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type SprintRetrospective struct {
	ID        uint        `gorm:"primaryKey" json:"id"`
	SprintID  uint        `gorm:"uniqueIndex;not null" json:"sprint_id"`
	Summary   string      `gorm:"type:text" json:"summary,omitempty"`
	HeldAt    time.Time   `json:"held_at"`
	CreatedBy uint        `json:"created_by"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Items     []RetroItem `gorm:"foreignKey:RetrospectiveID" json:"items,omitempty"`
}

type RetroCategory string

const (
	RetroWentWell   RetroCategory = "went_well"
	RetroImprove    RetroCategory = "improve"
	RetroActionItem RetroCategory = "action_item"
)

type RetroItem struct {
	ID              uint          `gorm:"primaryKey" json:"id"`
	RetrospectiveID uint          `gorm:"index;not null" json:"retrospective_id"`
	Category        RetroCategory `gorm:"size:30;not null" json:"category"`
	Content         string        `gorm:"size:1000;not null" json:"content"`
	Votes           int           `gorm:"default:0" json:"votes"`
	AssigneeID      *uint         `gorm:"index" json:"assignee_id,omitempty"` // Owner (action items)
	DueDate         *time.Time    `json:"due_date,omitempty"`
	Done            bool          `gorm:"default:false" json:"done"`
	CreatedAt       time.Time     `json:"created_at"`
	Assignee        *User         `gorm:"foreignKey:AssigneeID" json:"assignee,omitempty"`
}

type Notification struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	ProjectID *uint      `gorm:"index" json:"project_id,omitempty"`
	Kind      string     `gorm:"size:40;index" json:"kind,omitempty"`
	Title     string     `gorm:"size:200;not null" json:"title"`
	Message   string     `gorm:"size:1000;not null" json:"message"`
	Link      string     `gorm:"size:500" json:"link,omitempty"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// Notification kind constants for the Notification Module.
const (
	NotifSprintStarted  = "sprint_started"
	NotifTaskAssigned   = "task_assigned"
	NotifStoryCompleted = "story_completed"
	NotifCommentAdded   = "comment_added"
	NotifBugCreated     = "bug_created"
	NotifGeneric        = "general"
)

type ActivityLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ProjectID  uint      `gorm:"index" json:"project_id"` // 0 = system-wide (e.g. login)
	ActorID    uint      `gorm:"index;not null" json:"actor_id"`
	Action     string    `gorm:"size:80;not null;index" json:"action"`
	EntityType string    `gorm:"size:40;index" json:"entity_type"`
	EntityID   uint      `json:"entity_id"`
	Details    string    `gorm:"size:1000" json:"details,omitempty"`
	IP         string    `gorm:"size:64" json:"ip,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	Actor      *User     `json:"actor,omitempty"`
}

// Audit action constants for the Audit Logs module.
const (
	AuditLogin            = "login"
	AuditTaskUpdated      = "task_updated"
	AuditStoryUpdated     = "story_updated"
	AuditSprintStarted    = "sprint_started"
	AuditSprintCompleted  = "sprint_completed"
	AuditTaskDeleted      = "task_deleted"
	AuditPermissionChange = "permission_change"
)
