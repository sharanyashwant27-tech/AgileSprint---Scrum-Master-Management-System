package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/auth"
	"github.com/agilesprint/scrum-master/internal/models"
	"gorm.io/gorm"
)

type Service struct {
	DB       *gorm.DB
	Push     func(userID, projectID uint, n *models.Notification) // optional realtime hook
	Outbound func(userID, projectID uint, title, message, link string)
}

func New(db *gorm.DB) *Service {
	return &Service{DB: db}
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		out = fmt.Sprintf("org-%d", time.Now().Unix())
	}
	return out
}

func (s *Service) CreateOrganization(name, description string, ownerID uint) (*models.Organization, error) {
	org := models.Organization{
		Name:        name,
		Slug:        slugify(name),
		Description: description,
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&org).Error; err != nil {
			org.Slug = fmt.Sprintf("%s-%d", org.Slug, time.Now().Unix()%10000)
			if err := tx.Create(&org).Error; err != nil {
				return err
			}
		}
		member := models.OrgMember{
			OrganizationID: org.ID,
			UserID:         ownerID,
			Role:           models.RoleAdmin,
		}
		return tx.Create(&member).Error
	})
	return &org, err
}

func (s *Service) ListOrganizations(userID uint) ([]models.Organization, error) {
	var orgs []models.Organization
	err := s.DB.Joins("JOIN org_members ON org_members.organization_id = organizations.id").
		Where("org_members.user_id = ?", userID).
		Preload("Members.User").
		Find(&orgs).Error
	return orgs, err
}

func (s *Service) AddOrgMember(orgID, userID uint, role models.Role) (*models.OrgMember, error) {
	m := models.OrgMember{OrganizationID: orgID, UserID: userID, Role: role}
	if err := s.DB.Create(&m).Error; err != nil {
		return nil, err
	}
	s.DB.Preload("User").First(&m, m.ID)
	return &m, nil
}

func (s *Service) CreateProject(orgID uint, name, key, description string, boardType models.BoardType, creatorID uint, role models.Role) (*models.Project, error) {
	if boardType == "" {
		boardType = models.BoardScrum
	}
	key = strings.ToUpper(strings.TrimSpace(key))
	if key == "" {
		key = strings.ToUpper(name[:min(3, len(name))])
	}
	p := models.Project{
		OrganizationID: orgID,
		Name:           name,
		Key:            key,
		Description:    description,
		BoardType:      boardType,
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		pm := models.ProjectMember{ProjectID: p.ID, UserID: creatorID, Role: role}
		return tx.Create(&pm).Error
	})
	return &p, err
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *Service) ListProjects(orgID, userID uint) ([]models.Project, error) {
	return s.ListProjectsOpts(orgID, userID, false)
}

func (s *Service) ListProjectsOpts(orgID, userID uint, includeArchived bool) ([]models.Project, error) {
	var projects []models.Project
	q := s.DB.Model(&models.Project{})

	// Platform admins can see every project; others only see memberships.
	var user models.User
	isAdmin := s.DB.First(&user, userID).Error == nil && user.IsAdmin()
	if !isAdmin {
		q = q.Joins("JOIN project_members ON project_members.project_id = projects.id").
			Where("project_members.user_id = ?", userID)
	}
	if orgID > 0 {
		q = q.Where("projects.organization_id = ?", orgID)
	}
	if !includeArchived {
		q = q.Where("projects.archived_at IS NULL")
	}
	err := q.Preload("Members.User").Order("projects.id desc").Find(&projects).Error
	return projects, err
}

func (s *Service) UpdateProject(projectID uint, name, description string, boardType models.BoardType, actorID uint) (*models.Project, error) {
	var p models.Project
	if err := s.DB.First(&p, projectID).Error; err != nil {
		return nil, err
	}
	if p.IsArchived() {
		return nil, errors.New("cannot edit an archived project")
	}
	if name != "" {
		p.Name = name
	}
	p.Description = description
	if boardType != "" {
		p.BoardType = boardType
	}
	if err := s.DB.Save(&p).Error; err != nil {
		return nil, err
	}
	s.LogActivity(projectID, actorID, "project_updated", "project", projectID, p.Name)
	s.DB.Preload("Members.User").First(&p, p.ID)
	return &p, nil
}

func (s *Service) ArchiveProject(projectID uint, actorID uint) (*models.Project, error) {
	var p models.Project
	if err := s.DB.First(&p, projectID).Error; err != nil {
		return nil, err
	}
	if p.IsArchived() {
		return &p, nil
	}
	now := time.Now()
	p.ArchivedAt = &now
	if err := s.DB.Save(&p).Error; err != nil {
		return nil, err
	}
	s.LogActivity(projectID, actorID, "project_archived", "project", projectID, p.Name)
	return &p, nil
}

func (s *Service) UnarchiveProject(projectID uint, actorID uint) (*models.Project, error) {
	var p models.Project
	if err := s.DB.First(&p, projectID).Error; err != nil {
		return nil, err
	}
	p.ArchivedAt = nil
	if err := s.DB.Save(&p).Error; err != nil {
		return nil, err
	}
	s.LogActivity(projectID, actorID, "project_unarchived", "project", projectID, p.Name)
	return &p, nil
}

func (s *Service) AssignProductOwner(projectID, userID, actorID uint) (*models.ProjectMember, error) {
	var existing models.ProjectMember
	err := s.DB.Where("project_id = ? AND user_id = ?", projectID, userID).First(&existing).Error
	if err == nil {
		existing.Role = models.RoleProductOwner
		if err := s.DB.Save(&existing).Error; err != nil {
			return nil, err
		}
		s.Notify(userID, "Assigned as Product Owner", fmt.Sprintf("You are now Product Owner for project #%d", projectID), fmt.Sprintf("/#/projects/%d", projectID))
		s.DB.Preload("User").First(&existing, existing.ID)
		name := fmt.Sprintf("user #%d", userID)
		if existing.User != nil {
			name = existing.User.Name
		}
		s.LogActivity(projectID, actorID, models.AuditPermissionChange, "permission", existing.ID,
			fmt.Sprintf("Assigned Product Owner: %s", name))
		return &existing, nil
	}
	return s.AddProjectMemberAudit(projectID, userID, actorID, models.RoleProductOwner)
}

func (s *Service) AddComment(workItemID, authorID uint, body string) (*models.Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, errors.New("comment body required")
	}
	var item models.WorkItem
	if err := s.DB.First(&item, workItemID).Error; err != nil {
		return nil, err
	}
	c := models.Comment{WorkItemID: workItemID, AuthorID: authorID, Body: body}
	if err := s.DB.Create(&c).Error; err != nil {
		return nil, err
	}
	s.LogActivity(item.ProjectID, authorID, "commented", string(item.Type), item.ID, item.Key)
	s.DB.Preload("Author").First(&c, c.ID)
	authorName := "Someone"
	if c.Author != nil {
		authorName = c.Author.Name
	}
	msg := fmt.Sprintf("%s commented on %s: %s", authorName, item.Key, truncate(body, 80))
	link := fmt.Sprintf("/#/projects/%d/backlog", item.ProjectID)
	if item.AssigneeID != nil && *item.AssigneeID != authorID {
		s.NotifyKind(*item.AssigneeID, item.ProjectID, models.NotifCommentAdded, "Comment Added", msg, link)
	}
	if item.ReporterID != 0 && item.ReporterID != authorID && (item.AssigneeID == nil || *item.AssigneeID != item.ReporterID) {
		s.NotifyKind(item.ReporterID, item.ProjectID, models.NotifCommentAdded, "Comment Added", msg, link)
	}
	return &c, nil
}

func (s *Service) ListComments(workItemID uint) ([]models.Comment, error) {
	var list []models.Comment
	err := s.DB.Where("work_item_id = ?", workItemID).Preload("Author").Order("id asc").Find(&list).Error
	return list, err
}

func (s *Service) AddAttachment(workItemID, uploaderID uint, filename, contentType, url string, sizeBytes int64) (*models.Attachment, error) {
	if filename == "" || url == "" {
		return nil, errors.New("filename and url required")
	}
	var item models.WorkItem
	if err := s.DB.First(&item, workItemID).Error; err != nil {
		return nil, err
	}
	att := models.Attachment{
		WorkItemID: workItemID, UploadedBy: uploaderID,
		Filename: filename, ContentType: contentType, URL: url, SizeBytes: sizeBytes,
	}
	if err := s.DB.Create(&att).Error; err != nil {
		return nil, err
	}
	s.LogActivity(item.ProjectID, uploaderID, "attachment_added", string(item.Type), item.ID, filename)
	s.DB.Preload("Uploader").First(&att, att.ID)
	return &att, nil
}

func (s *Service) ListAttachments(workItemID uint) ([]models.Attachment, error) {
	var list []models.Attachment
	err := s.DB.Where("work_item_id = ?", workItemID).Preload("Uploader").Order("id desc").Find(&list).Error
	return list, err
}

func (s *Service) DeleteAttachment(attachmentID, actorID uint) error {
	var att models.Attachment
	if err := s.DB.First(&att, attachmentID).Error; err != nil {
		return err
	}
	var item models.WorkItem
	_ = s.DB.First(&item, att.WorkItemID).Error
	if err := s.DB.Delete(&att).Error; err != nil {
		return err
	}
	if item.ID > 0 {
		s.LogActivity(item.ProjectID, actorID, "attachment_removed", string(item.Type), item.ID, att.Filename)
	}
	return nil
}

func (s *Service) AddProjectMember(projectID, userID uint, role models.Role) (*models.ProjectMember, error) {
	m := models.ProjectMember{ProjectID: projectID, UserID: userID, Role: role}
	if err := s.DB.Create(&m).Error; err != nil {
		return nil, err
	}
	s.Notify(userID, "Added to project", fmt.Sprintf("You were added to project #%d as %s", projectID, role), fmt.Sprintf("/#/projects/%d", projectID))
	s.DB.Preload("User").First(&m, m.ID)
	return &m, nil
}

// AddProjectMemberAudit adds a member and records a permission audit entry.
func (s *Service) AddProjectMemberAudit(projectID, userID, actorID uint, role models.Role) (*models.ProjectMember, error) {
	m, err := s.AddProjectMember(projectID, userID, role)
	if err != nil {
		return nil, err
	}
	name := fmt.Sprintf("user #%d", userID)
	if m.User != nil {
		name = m.User.Name
	}
	s.LogActivity(projectID, actorID, models.AuditPermissionChange, "permission", m.ID,
		fmt.Sprintf("Granted role %s to %s", role, name))
	return m, nil
}

// IssueRefreshToken creates and persists a new refresh token for a user.
func (s *Service) IssueRefreshToken(userID uint, ttl time.Duration) (*models.RefreshToken, error) {
	tok, err := auth.RandomToken(32)
	if err != nil {
		return nil, err
	}
	rt := models.RefreshToken{
		UserID:    userID,
		Token:     tok,
		ExpiresAt: time.Now().Add(ttl),
	}
	if err := s.DB.Create(&rt).Error; err != nil {
		return nil, err
	}
	return &rt, nil
}

// ConsumeRefreshToken validates a refresh token and rotates it, returning the
// user and a freshly issued replacement token.
func (s *Service) ConsumeRefreshToken(token string, ttl time.Duration) (*models.User, *models.RefreshToken, error) {
	var rt models.RefreshToken
	if err := s.DB.Where("token = ?", token).First(&rt).Error; err != nil {
		return nil, nil, errors.New("invalid refresh token")
	}
	if rt.RevokedAt != nil || time.Now().After(rt.ExpiresAt) {
		return nil, nil, errors.New("refresh token expired")
	}
	var user models.User
	if err := s.DB.First(&user, rt.UserID).Error; err != nil {
		return nil, nil, errors.New("user not found")
	}
	now := time.Now()
	rt.RevokedAt = &now
	s.DB.Save(&rt)
	next, err := s.IssueRefreshToken(user.ID, ttl)
	if err != nil {
		return nil, nil, err
	}
	return &user, next, nil
}

// RevokeRefreshToken marks a refresh token as revoked (logout).
func (s *Service) RevokeRefreshToken(token string) error {
	now := time.Now()
	return s.DB.Model(&models.RefreshToken{}).
		Where("token = ?", token).
		Update("revoked_at", now).Error
}

// ChangePassword verifies the current password and sets a new one.
func (s *Service) ChangePassword(userID uint, current, next string) error {
	var user models.User
	if err := s.DB.First(&user, userID).Error; err != nil {
		return errors.New("user not found")
	}
	if !auth.CheckPassword(user.PasswordHash, current) {
		return errors.New("current password is incorrect")
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	user.PasswordHash = hash
	if err := s.DB.Save(&user).Error; err != nil {
		return err
	}
	// Invalidate outstanding refresh tokens.
	now := time.Now()
	s.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", userID).Update("revoked_at", now)
	return nil
}

// BeginPasswordReset generates a reset token for the email (if it exists).
func (s *Service) BeginPasswordReset(email string) (string, *models.User, error) {
	var user models.User
	if err := s.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return "", nil, nil // do not leak existence
	}
	tok, err := auth.RandomToken(24)
	if err != nil {
		return "", nil, err
	}
	exp := time.Now().Add(1 * time.Hour)
	user.ResetToken = tok
	user.ResetTokenExpires = &exp
	if err := s.DB.Save(&user).Error; err != nil {
		return "", nil, err
	}
	return tok, &user, nil
}

// ResetPassword completes a password reset using a valid token.
func (s *Service) ResetPassword(token, newPassword string) error {
	var user models.User
	if err := s.DB.Where("reset_token = ?", token).First(&user).Error; err != nil {
		return errors.New("invalid or expired token")
	}
	if user.ResetTokenExpires == nil || time.Now().After(*user.ResetTokenExpires) {
		return errors.New("invalid or expired token")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	user.PasswordHash = hash
	user.ResetToken = ""
	user.ResetTokenExpires = nil
	if err := s.DB.Save(&user).Error; err != nil {
		return err
	}
	now := time.Now()
	s.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", user.ID).Update("revoked_at", now)
	return nil
}

// SetVerifyToken assigns a fresh email-verification token to a user.
func (s *Service) SetVerifyToken(userID uint) (string, error) {
	tok, err := auth.RandomToken(24)
	if err != nil {
		return "", err
	}
	if err := s.DB.Model(&models.User{}).Where("id = ?", userID).Update("verify_token", tok).Error; err != nil {
		return "", err
	}
	return tok, nil
}

// VerifyEmail marks a user verified given a valid token.
func (s *Service) VerifyEmail(token string) error {
	if token == "" {
		return errors.New("invalid token")
	}
	var user models.User
	if err := s.DB.Where("verify_token = ?", token).First(&user).Error; err != nil {
		return errors.New("invalid token")
	}
	user.EmailVerified = true
	user.VerifyToken = ""
	return s.DB.Save(&user).Error
}

// EnableMFA finalizes MFA enrollment after code verification.
func (s *Service) EnableMFA(userID uint, secret string) error {
	return s.DB.Model(&models.User{}).Where("id = ?", userID).
		Updates(map[string]any{"mfa_enabled": true, "mfa_secret": secret}).Error
}

// DisableMFA turns MFA off for a user.
func (s *Service) DisableMFA(userID uint) error {
	return s.DB.Model(&models.User{}).Where("id = ?", userID).
		Updates(map[string]any{"mfa_enabled": false, "mfa_secret": ""}).Error
}

// UserProjectRole returns the caller's role within a project, or an error if
// they are not a member.
func (s *Service) UserProjectRole(userID, projectID uint) (models.Role, error) {
	var m models.ProjectMember
	if err := s.DB.Where("project_id = ? AND user_id = ?", projectID, userID).First(&m).Error; err != nil {
		return "", err
	}
	return m.Role, nil
}

// ProjectIDOfSprint resolves the owning project of a sprint.
func (s *Service) ProjectIDOfSprint(sprintID uint) (uint, error) {
	var sp models.Sprint
	if err := s.DB.Select("project_id").First(&sp, sprintID).Error; err != nil {
		return 0, err
	}
	return sp.ProjectID, nil
}

// ProjectIDOfWorkItem resolves the owning project of a work item.
func (s *Service) ProjectIDOfWorkItem(itemID uint) (uint, error) {
	var wi models.WorkItem
	if err := s.DB.Select("project_id").First(&wi, itemID).Error; err != nil {
		return 0, err
	}
	return wi.ProjectID, nil
}

// ProjectIDOfStandup resolves the owning project of a standup.
func (s *Service) ProjectIDOfStandup(standupID uint) (uint, error) {
	var st models.DailyStandup
	if err := s.DB.Select("project_id").First(&st, standupID).Error; err != nil {
		return 0, err
	}
	return st.ProjectID, nil
}

// ProjectIDOfRetro resolves the owning project via the retro's sprint.
func (s *Service) ProjectIDOfRetro(retroID uint) (uint, error) {
	var r models.SprintRetrospective
	if err := s.DB.Select("sprint_id").First(&r, retroID).Error; err != nil {
		return 0, err
	}
	return s.ProjectIDOfSprint(r.SprintID)
}

// ProjectIDOfRetroItem resolves the project via the retro item's retrospective.
func (s *Service) ProjectIDOfRetroItem(itemID uint) (uint, error) {
	var it models.RetroItem
	if err := s.DB.Select("retrospective_id").First(&it, itemID).Error; err != nil {
		return 0, err
	}
	return s.ProjectIDOfRetro(it.RetrospectiveID)
}

// ProjectIDOfProjectMember resolves the project for a membership row.
func (s *Service) ProjectIDOfProjectMember(memberID uint) (uint, error) {
	var m models.ProjectMember
	if err := s.DB.Select("project_id").First(&m, memberID).Error; err != nil {
		return 0, err
	}
	return m.ProjectID, nil
}

// ProjectIDOfAttachment resolves the project via the attachment's work item.
func (s *Service) ProjectIDOfAttachment(attachmentID uint) (uint, error) {
	var att models.Attachment
	if err := s.DB.Select("work_item_id").First(&att, attachmentID).Error; err != nil {
		return 0, err
	}
	return s.ProjectIDOfWorkItem(att.WorkItemID)
}

// SetSprintGoal updates a sprint's goal (Product Owner / Scrum Master).
func (s *Service) SetSprintGoal(sprintID uint, goal string, actorID uint) (*models.Sprint, error) {
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}
	sprint.Goal = goal
	if err := s.DB.Save(&sprint).Error; err != nil {
		return nil, err
	}
	s.LogActivity(sprint.ProjectID, actorID, "sprint_goal_set", "sprint", sprint.ID, goal)
	return &sprint, nil
}

// AssignWorkItem sets the assignee of a work item (Scrum Master).
func (s *Service) AssignWorkItem(itemID uint, assigneeID *uint, actorID uint) (*models.WorkItem, error) {
	var item models.WorkItem
	if err := s.DB.First(&item, itemID).Error; err != nil {
		return nil, err
	}
	item.AssigneeID = assigneeID
	if err := s.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	s.SyncTypedWorkItem(&item)
	s.LogActivity(item.ProjectID, actorID, "assigned", string(item.Type), item.ID, item.Title)
	if assigneeID != nil {
		s.NotifyKind(*assigneeID, item.ProjectID, models.NotifTaskAssigned,
			"Task Assigned",
			fmt.Sprintf("%s: %s was assigned to you", item.Key, item.Title),
			fmt.Sprintf("/#/projects/%d/board", item.ProjectID),
		)
	}
	return &item, nil
}

// AcceptWorkItem marks a story/bug as accepted by the Product Owner.
func (s *Service) AcceptWorkItem(itemID, actorID uint, accepted bool) (*models.WorkItem, error) {
	var item models.WorkItem
	if err := s.DB.First(&item, itemID).Error; err != nil {
		return nil, err
	}
	item.Accepted = accepted
	if accepted {
		now := time.Now()
		item.AcceptedByID = &actorID
		item.AcceptedAt = &now
	} else {
		item.AcceptedByID = nil
		item.AcceptedAt = nil
	}
	if err := s.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	s.SyncTypedWorkItem(&item)
	action := "accepted"
	if !accepted {
		action = "acceptance_revoked"
	}
	s.LogActivity(item.ProjectID, actorID, action, string(item.Type), item.ID, item.Title)
	if item.AssigneeID != nil && accepted {
		s.Notify(*item.AssigneeID, "Story accepted", item.Key+": "+item.Title+" was accepted", fmt.Sprintf("/#/projects/%d/board", item.ProjectID))
	}
	return &item, nil
}

// LogWork records time against a work item and reduces remaining hours.
func (s *Service) LogWork(itemID, userID uint, hours float64, description string) (*models.WorkLog, error) {
	if hours <= 0 {
		return nil, errors.New("hours must be positive")
	}
	var item models.WorkItem
	if err := s.DB.First(&item, itemID).Error; err != nil {
		return nil, err
	}
	wl := models.WorkLog{
		WorkItemID:  itemID,
		UserID:      userID,
		Hours:       hours,
		Description: description,
		LoggedAt:    time.Now(),
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&wl).Error; err != nil {
			return err
		}
		item.LoggedHours += hours
		item.RemainingHours -= hours
		if item.RemainingHours < 0 {
			item.RemainingHours = 0
		}
		return tx.Save(&item).Error
	})
	if err != nil {
		return nil, err
	}
	s.SyncTypedWorkItem(&item)
	s.LogActivity(item.ProjectID, userID, "logged_work", string(item.Type), item.ID, fmt.Sprintf("%.1fh", hours))
	s.DB.Preload("User").First(&wl, wl.ID)
	return &wl, nil
}

// ListWorkLogs returns the work logs for an item.
func (s *Service) ListWorkLogs(itemID uint) ([]models.WorkLog, error) {
	var logs []models.WorkLog
	err := s.DB.Where("work_item_id = ?", itemID).Preload("User").Order("logged_at desc").Find(&logs).Error
	return logs, err
}

// CompleteWorkItem marks an item done (Developer completing a story/task).
func (s *Service) CompleteWorkItem(itemID, actorID uint) (*models.WorkItem, error) {
	return s.UpdateWorkItemStatus(itemID, models.StatusDone, actorID)
}

// AssignedWorkItems returns work items assigned to a user, optionally scoped.
func (s *Service) AssignedWorkItems(userID uint, projectID uint) ([]models.WorkItem, error) {
	var items []models.WorkItem
	q := s.DB.Where("assignee_id = ?", userID).
		Preload("Sprint").Preload("Reporter").
		Order("updated_at desc")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := q.Find(&items).Error
	return items, err
}

func (s *Service) nextWorkItemKey(projectID uint) (string, error) {
	var project models.Project
	if err := s.DB.First(&project, projectID).Error; err != nil {
		return "", err
	}
	var count int64
	s.DB.Model(&models.WorkItem{}).Where("project_id = ?", projectID).Count(&count)
	return fmt.Sprintf("%s-%d", project.Key, count+1), nil
}

func (s *Service) CreateWorkItem(item *models.WorkItem) error {
	key, err := s.nextWorkItemKey(item.ProjectID)
	if err != nil {
		return err
	}
	item.Key = key
	if item.Status == "" {
		item.Status = models.StatusBacklog
	}
	if item.Priority == "" {
		item.Priority = models.PriorityMedium
	}
	item.RemainingHours = item.EstimateHours
	if item.Status == models.StatusDone && item.CompletedAt == nil {
		now := time.Now()
		item.CompletedAt = &now
		if item.StartedAt == nil {
			item.StartedAt = &now
		}
	}
	if err := s.DB.Create(item).Error; err != nil {
		return err
	}
	s.SyncTypedWorkItem(item)
	s.LogActivity(item.ProjectID, item.ReporterID, "created", string(item.Type), item.ID, item.Title)
	if item.AssigneeID != nil {
		s.NotifyKind(*item.AssigneeID, item.ProjectID, models.NotifTaskAssigned,
			"Task Assigned",
			fmt.Sprintf("%s: %s was assigned to you", item.Key, item.Title),
			fmt.Sprintf("/#/projects/%d/board", item.ProjectID),
		)
	}
	if item.Type == models.TypeBug {
		s.NotifyProjectMembers(item.ProjectID, item.ReporterID, models.NotifBugCreated,
			"Bug Created",
			fmt.Sprintf("%s: %s", item.Key, item.Title),
			fmt.Sprintf("/#/projects/%d/backlog", item.ProjectID),
		)
	}
	return nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func (s *Service) UpdateWorkItemStatus(id uint, status models.WorkItemStatus, actorID uint) (*models.WorkItem, error) {
	status = models.NormalizeStatus(status)
	valid := false
	for _, col := range models.BoardColumns {
		if status == col {
			valid = true
			break
		}
	}
	if !valid {
		return nil, errors.New("invalid board status")
	}

	var item models.WorkItem
	if err := s.DB.First(&item, id).Error; err != nil {
		return nil, err
	}
	item.Status = status
	now := time.Now()
	switch status {
	case models.StatusInProgress, models.StatusCodeReview, models.StatusTesting, models.StatusTodo:
		if item.StartedAt == nil && status != models.StatusTodo {
			item.StartedAt = &now
		}
		if status != models.StatusDone {
			item.CompletedAt = nil
		}
	case models.StatusDone:
		item.RemainingHours = 0
		if item.CompletedAt == nil {
			item.CompletedAt = &now
		}
		if item.StartedAt == nil {
			if item.CreatedAt.IsZero() {
				item.StartedAt = &now
			} else {
				created := item.CreatedAt
				item.StartedAt = &created
			}
		}
	case models.StatusBacklog:
		// Returned to backlog — clear completion, keep started for history if needed.
		item.CompletedAt = nil
	}
	if err := s.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	s.SyncTypedWorkItem(&item)
	s.LogActivity(item.ProjectID, actorID, "status_changed", string(item.Type), item.ID, string(status))
	if status == models.StatusDone {
		label := "Story Completed"
		kind := models.NotifStoryCompleted
		if item.Type == models.TypeBug {
			label = "Bug Completed"
		} else if item.Type == models.TypeTask {
			label = "Task Completed"
		}
		s.NotifyProjectMembers(item.ProjectID, actorID, kind, label,
			fmt.Sprintf("%s: %s is done", item.Key, item.Title),
			fmt.Sprintf("/#/projects/%d/board", item.ProjectID),
		)
	}
	if item.SprintID != nil {
		_ = s.SnapshotBurndown(*item.SprintID)
	}
	return &item, nil
}

func (s *Service) MoveToSprint(workItemID, sprintID uint, actorID uint) (*models.WorkItem, error) {
	var item models.WorkItem
	if err := s.DB.First(&item, workItemID).Error; err != nil {
		return nil, err
	}
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}
	if item.ProjectID != sprint.ProjectID {
		return nil, errors.New("sprint belongs to another project")
	}
	item.SprintID = &sprintID
	if item.Status == models.StatusBacklog {
		item.Status = models.StatusTodo
	}
	if err := s.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	s.SyncTypedWorkItem(&item)
	s.LogActivity(item.ProjectID, actorID, "moved_to_sprint", string(item.Type), item.ID, sprint.Name)
	_ = s.SnapshotBurndown(sprintID)
	return &item, nil
}

func (s *Service) CreateSprint(sprint *models.Sprint, memberIDs ...uint) error {
	if sprint.Status == "" {
		sprint.Status = models.SprintPlanned
	}
	if sprint.DurationDays <= 0 {
		sprint.DurationDays = 14
	}
	if sprint.StartDate != nil && sprint.EndDate == nil {
		end := sprint.StartDate.AddDate(0, 0, sprint.DurationDays)
		sprint.EndDate = &end
	}
	if sprint.StartDate != nil && sprint.EndDate != nil {
		days := int(sprint.EndDate.Sub(*sprint.StartDate).Hours() / 24)
		if days > 0 {
			sprint.DurationDays = days
		}
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(sprint).Error; err != nil {
			return err
		}
		seen := map[uint]bool{}
		for _, userID := range memberIDs {
			if userID == 0 || seen[userID] {
				continue
			}
			seen[userID] = true
			if err := tx.Create(&models.SprintMember{SprintID: sprint.ID, UserID: userID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) StartSprint(sprintID, actorID uint) (*models.Sprint, error) {
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}
	if sprint.Status == models.SprintCompleted || sprint.Status == models.SprintCancelled {
		return nil, errors.New("cannot start a completed or cancelled sprint")
	}
	if sprint.Status == models.SprintActive {
		return &sprint, nil
	}
	// Complete any other active sprint
	s.DB.Model(&models.Sprint{}).
		Where("project_id = ? AND status = ? AND id != ?", sprint.ProjectID, models.SprintActive, sprintID).
		Update("status", models.SprintCompleted)

	now := time.Now()
	sprint.Status = models.SprintActive
	if sprint.StartDate == nil {
		sprint.StartDate = &now
	}
	if sprint.EndDate == nil {
		days := sprint.DurationDays
		if days <= 0 {
			days = 14
		}
		end := now.AddDate(0, 0, days)
		sprint.EndDate = &end
		sprint.DurationDays = days
	}
	if err := s.DB.Save(&sprint).Error; err != nil {
		return nil, err
	}
	s.LogActivity(sprint.ProjectID, actorID, models.AuditSprintStarted, "sprint", sprint.ID, sprint.Name)
	_ = s.SnapshotBurndown(sprint.ID)
	s.NotifyProjectMembers(sprint.ProjectID, actorID, models.NotifSprintStarted,
		"Sprint Started",
		fmt.Sprintf("%s is now active. Goal: %s", sprint.Name, sprint.Goal),
		fmt.Sprintf("/#/projects/%d/board", sprint.ProjectID),
	)
	return &sprint, nil
}

func (s *Service) CompleteSprint(sprintID, actorID uint) (*models.Sprint, error) {
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}
	if sprint.Status != models.SprintActive && sprint.Status != models.SprintPlanned {
		return nil, errors.New("only planned or active sprints can be completed")
	}
	sprint.Status = models.SprintCompleted
	if err := s.DB.Save(&sprint).Error; err != nil {
		return nil, err
	}
	// Unfinished items back to backlog
	s.DB.Model(&models.WorkItem{}).
		Where("sprint_id = ? AND status != ?", sprintID, models.StatusDone).
		Updates(map[string]any{"sprint_id": nil, "status": models.StatusBacklog})
	s.LogActivity(sprint.ProjectID, actorID, models.AuditSprintCompleted, "sprint", sprint.ID, sprint.Name)
	_ = s.SnapshotBurndown(sprint.ID)
	return &sprint, nil
}

func (s *Service) CancelSprint(sprintID, actorID uint) (*models.Sprint, error) {
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}
	if sprint.Status == models.SprintCompleted || sprint.Status == models.SprintCancelled {
		return nil, errors.New("sprint is already completed or cancelled")
	}
	sprint.Status = models.SprintCancelled
	if err := s.DB.Save(&sprint).Error; err != nil {
		return nil, err
	}
	// Return all unfinished items to the product backlog
	s.DB.Model(&models.WorkItem{}).
		Where("sprint_id = ? AND status != ?", sprintID, models.StatusDone).
		Updates(map[string]any{"sprint_id": nil, "status": models.StatusBacklog})
	s.LogActivity(sprint.ProjectID, actorID, "sprint_cancelled", "sprint", sprint.ID, sprint.Name)
	return &sprint, nil
}

func (s *Service) SnapshotBurndown(sprintID uint) error {
	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return err
	}
	remaining, total := s.sprintPoints(sprintID)
	ideal := s.idealRemaining(sprint, total, time.Now())

	day := time.Now().Truncate(24 * time.Hour)
	var existing models.BurndownPoint
	err := s.DB.Where("sprint_id = ? AND date = ?", sprintID, day).First(&existing).Error
	if err == nil {
		existing.RemainingPoints = remaining
		existing.IdealPoints = ideal
		return s.DB.Save(&existing).Error
	}
	point := models.BurndownPoint{
		SprintID:        sprintID,
		Date:            day,
		RemainingPoints: remaining,
		IdealPoints:     ideal,
	}
	return s.DB.Create(&point).Error
}

func (s *Service) sprintPoints(sprintID uint) (remaining, total int) {
	s.DB.Model(&models.WorkItem{}).
		Where("sprint_id = ? AND status != ?", sprintID, models.StatusDone).
		Select("COALESCE(SUM(story_points),0)").Scan(&remaining)
	s.DB.Model(&models.WorkItem{}).
		Where("sprint_id = ?", sprintID).
		Select("COALESCE(SUM(story_points),0)").Scan(&total)
	return remaining, total
}

func (s *Service) idealRemaining(sprint models.Sprint, total int, at time.Time) float64 {
	if sprint.StartDate == nil || sprint.EndDate == nil {
		return float64(total)
	}
	totalDays := sprint.EndDate.Sub(*sprint.StartDate).Hours() / 24
	if totalDays < 1 {
		totalDays = 1
	}
	elapsed := at.Sub(*sprint.StartDate).Hours() / 24
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > totalDays {
		elapsed = totalDays
	}
	ideal := float64(total) * (1 - elapsed/totalDays)
	if ideal < 0 {
		ideal = 0
	}
	return ideal
}

// BurndownSeries is an auto-generated sprint burndown with ideal and actual lines.
type BurndownSeries struct {
	SprintID        uint                  `json:"sprint_id"`
	SprintName      string                `json:"sprint_name"`
	StartDate       *time.Time            `json:"start_date,omitempty"`
	EndDate         *time.Time            `json:"end_date,omitempty"`
	TotalPoints     int                   `json:"total_points"`
	RemainingWork   int                   `json:"remaining_work"`
	CompletedPoints int                   `json:"completed_points"`
	AutoGenerated   bool                  `json:"auto_generated"`
	Points          []BurndownSeriesPoint `json:"points"`
}

type BurndownSeriesPoint struct {
	Date            time.Time `json:"date"`
	IdealPoints     float64   `json:"ideal_points"`
	ActualPoints    *float64  `json:"actual_points"`    // nil for future days
	RemainingPoints *float64  `json:"remaining_points"` // alias of actual for clients
	RemainingWork   *float64  `json:"remaining_work"`   // alias of actual for clients
}

// BuildBurndown auto-generates Ideal Line + Actual/Remaining Work for the sprint window.
func (s *Service) BuildBurndown(sprintID uint) (*BurndownSeries, error) {
	_ = s.SnapshotBurndown(sprintID)

	var sprint models.Sprint
	if err := s.DB.First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}

	remaining, total := s.sprintPoints(sprintID)
	start := time.Now().Truncate(24 * time.Hour)
	end := start.AddDate(0, 0, 13)
	if sprint.StartDate != nil {
		start = sprint.StartDate.Truncate(24 * time.Hour)
	}
	if sprint.EndDate != nil {
		end = sprint.EndDate.Truncate(24 * time.Hour)
	} else if sprint.DurationDays > 0 {
		end = start.AddDate(0, 0, sprint.DurationDays)
	}
	if end.Before(start) {
		end = start
	}

	var stored []models.BurndownPoint
	_ = s.DB.Where("sprint_id = ?", sprintID).Order("date asc").Find(&stored)
	byDay := map[string]models.BurndownPoint{}
	for _, p := range stored {
		key := p.Date.Truncate(24 * time.Hour).Format("2006-01-02")
		byDay[key] = p
	}

	today := time.Now().Truncate(24 * time.Hour)
	var points []BurndownSeriesPoint
	var lastActual *float64
	init := float64(total)
	lastActual = &init

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		day := d.Truncate(24 * time.Hour)
		ideal := s.idealRemaining(sprint, total, day)
		pt := BurndownSeriesPoint{
			Date:        day,
			IdealPoints: ideal,
		}

		key := day.Format("2006-01-02")
		if sp, ok := byDay[key]; ok {
			v := float64(sp.RemainingPoints)
			pt.ActualPoints = &v
			pt.RemainingPoints = &v
			pt.RemainingWork = &v
			lastActual = &v
		} else if day.Equal(today) {
			v := float64(remaining)
			pt.ActualPoints = &v
			pt.RemainingPoints = &v
			pt.RemainingWork = &v
			lastActual = &v
		} else if day.Before(today) && lastActual != nil {
			// Carry forward last known remaining work for days without a snapshot.
			v := *lastActual
			pt.ActualPoints = &v
			pt.RemainingPoints = &v
			pt.RemainingWork = &v
		}
		// Future days: ideal only (actual left null).

		points = append(points, pt)
	}

	return &BurndownSeries{
		SprintID:        sprint.ID,
		SprintName:      sprint.Name,
		StartDate:       sprint.StartDate,
		EndDate:         sprint.EndDate,
		TotalPoints:     total,
		RemainingWork:   remaining,
		CompletedPoints: total - remaining,
		AutoGenerated:   true,
		Points:          points,
	}, nil
}

type VelocityPoint struct {
	SprintID   uint                `json:"sprint_id"`
	SprintName string              `json:"sprint_name"`
	Status     models.SprintStatus `json:"status"`
	Committed  int                 `json:"committed"`
	Completed  int                 `json:"completed"`
}

type VelocitySeries struct {
	Points           []VelocityPoint `json:"points"`
	Average          float64         `json:"average"`
	SprintsInAverage int             `json:"sprints_in_average"`
	Limit            int             `json:"limit"`
}

// Velocity returns committed vs completed story points for recent sprints (default last 4).
func (s *Service) Velocity(projectID uint) ([]VelocityPoint, error) {
	series, err := s.BuildVelocity(projectID, 4)
	if err != nil {
		return nil, err
	}
	return series.Points, nil
}

func (s *Service) BuildVelocity(projectID uint, limit int) (*VelocitySeries, error) {
	if limit <= 0 {
		limit = 4
	}
	var sprints []models.Sprint
	if err := s.DB.Where("project_id = ? AND status IN ?", projectID,
		[]models.SprintStatus{models.SprintCompleted, models.SprintActive, models.SprintPlanned}).
		Order("id asc").Find(&sprints).Error; err != nil {
		return nil, err
	}
	if len(sprints) > limit {
		sprints = sprints[len(sprints)-limit:]
	}

	out := make([]VelocityPoint, 0, len(sprints))
	sumCompleted := 0
	avgCount := 0
	for _, sp := range sprints {
		var committed, completed int
		s.DB.Model(&models.WorkItem{}).Where("sprint_id = ?", sp.ID).
			Select("COALESCE(SUM(story_points),0)").Scan(&committed)
		s.DB.Model(&models.WorkItem{}).Where("sprint_id = ? AND status = ?", sp.ID, models.StatusDone).
			Select("COALESCE(SUM(story_points),0)").Scan(&completed)

		out = append(out, VelocityPoint{
			SprintID: sp.ID, SprintName: sp.Name, Status: sp.Status,
			Committed: committed, Completed: completed,
		})
		// Average velocity = mean completed points across finished sprints only.
		if sp.Status == models.SprintCompleted {
			sumCompleted += completed
			avgCount++
		}
	}
	avg := 0.0
	if avgCount > 0 {
		avg = float64(sumCompleted) / float64(avgCount)
	}
	return &VelocitySeries{
		Points: out, Average: avg, SprintsInAverage: avgCount, Limit: limit,
	}, nil
}

func (s *Service) Board(projectID uint, sprintID *uint) (map[string][]models.WorkItem, error) {
	q := s.DB.Where("project_id = ? AND type IN ?", projectID, []models.WorkItemType{
		models.TypeStory, models.TypeTask, models.TypeBug,
	}).Preload("Assignee").Order("order_index asc, id asc")
	if sprintID != nil {
		// Sprint board: committed sprint items + product-backlog candidates in Backlog.
		q = q.Where("sprint_id = ? OR (sprint_id IS NULL AND status = ?)", *sprintID, models.StatusBacklog)
	}
	var items []models.WorkItem
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	board := map[string][]models.WorkItem{}
	for _, col := range models.BoardColumns {
		board[string(col)] = []models.WorkItem{}
	}
	for _, it := range items {
		st := string(models.NormalizeStatus(it.Status))
		// Uncommitted backlog candidates always land in Backlog.
		if it.SprintID == nil {
			st = string(models.StatusBacklog)
		}
		if _, ok := board[st]; !ok {
			board[st] = []models.WorkItem{}
		}
		board[st] = append(board[st], it)
	}
	return board, nil
}

func (s *Service) ProductBacklog(projectID uint) ([]models.WorkItem, error) {
	var items []models.WorkItem
	// Epics always appear; stories/bugs only when not yet committed to a sprint.
	err := s.DB.Where("project_id = ? AND type IN ? AND (type = ? OR sprint_id IS NULL)",
		projectID,
		[]models.WorkItemType{models.TypeEpic, models.TypeStory, models.TypeBug},
		models.TypeEpic,
	).
		Preload("Assignee").
		Preload("Children", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Assignee").Order("order_index asc, id asc")
		}).
		Order("type asc, priority desc, order_index asc, id asc").
		Find(&items).Error
	return items, err
}

func (s *Service) SprintBacklog(sprintID uint) ([]models.WorkItem, error) {
	var items []models.WorkItem
	err := s.DB.Where("sprint_id = ?", sprintID).Preload("Assignee").
		Order("order_index asc").Find(&items).Error
	return items, err
}

func (s *Service) Notify(userID uint, title, message, link string) {
	s.NotifyKind(userID, 0, models.NotifGeneric, title, message, link)
}

// NotifyKind persists a typed notification and pushes it over WebSockets when configured.
func (s *Service) NotifyKind(userID, projectID uint, kind, title, message, link string) *models.Notification {
	if userID == 0 {
		return nil
	}
	n := models.Notification{
		UserID: userID, Title: title, Message: message, Link: link, Kind: kind,
	}
	if projectID > 0 {
		n.ProjectID = &projectID
	}
	if kind == "" {
		n.Kind = models.NotifGeneric
	}
	_ = s.DB.Create(&n).Error
	if s.Push != nil {
		s.Push(userID, projectID, &n)
	}
	if s.Outbound != nil {
		s.Outbound(userID, projectID, title, message, link)
	}
	return &n
}

// NotifyProjectMembers sends the same notification to every project member (except skipUserID).
func (s *Service) NotifyProjectMembers(projectID, skipUserID uint, kind, title, message, link string) {
	var members []models.ProjectMember
	_ = s.DB.Where("project_id = ?", projectID).Find(&members)
	for _, m := range members {
		if m.UserID == skipUserID {
			continue
		}
		s.NotifyKind(m.UserID, projectID, kind, title, message, link)
	}
}

func (s *Service) LogActivity(projectID, actorID uint, action, entityType string, entityID uint, details string) {
	s.LogActivityIP(projectID, actorID, action, entityType, entityID, details, "")
}

func (s *Service) LogActivityIP(projectID, actorID uint, action, entityType string, entityID uint, details, ip string) {
	log := models.ActivityLog{
		ProjectID: projectID, ActorID: actorID, Action: action,
		EntityType: entityType, EntityID: entityID, Details: details, IP: ip,
	}
	_ = s.DB.Create(&log).Error
}

// DeleteWorkItem soft-deletes a work item and writes an audit entry.
func (s *Service) DeleteWorkItem(itemID, actorID uint) (*models.WorkItem, error) {
	var item models.WorkItem
	if err := s.DB.First(&item, itemID).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Delete(&item).Error; err != nil {
		return nil, err
	}
	s.RemoveTypedWorkItem(&item)
	action := models.AuditTaskDeleted
	if item.Type == models.TypeStory {
		action = "story_deleted"
	} else if item.Type == models.TypeBug {
		action = "bug_deleted"
	}
	s.LogActivity(item.ProjectID, actorID, action, string(item.Type), item.ID,
		fmt.Sprintf("%s: %s", item.Key, item.Title))
	if item.SprintID != nil {
		_ = s.SnapshotBurndown(*item.SprintID)
	}
	return &item, nil
}

// ListAuditLogs returns filtered audit/activity entries visible to the caller.
type AuditFilter struct {
	ProjectID  uint
	Action     string
	EntityType string
	ActorID    uint
	From       *time.Time
	To         *time.Time
	Limit      int
}

func (s *Service) ListAuditLogs(f AuditFilter) ([]models.ActivityLog, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	q := s.DB.Model(&models.ActivityLog{}).Preload("Actor").Order("id desc")
	if f.ProjectID > 0 {
		// Include project events plus system login events for members of the project.
		q = q.Where("project_id = ? OR (project_id = 0 AND action = ?)", f.ProjectID, models.AuditLogin)
	}
	if f.Action != "" {
		switch f.Action {
		case models.AuditTaskDeleted, "deleted":
			q = q.Where("action IN ?", []string{models.AuditTaskDeleted, "story_deleted", "bug_deleted"})
		default:
			q = q.Where("action = ?", f.Action)
		}
	}
	if f.EntityType != "" {
		q = q.Where("entity_type = ?", f.EntityType)
	}
	if f.ActorID > 0 {
		q = q.Where("actor_id = ?", f.ActorID)
	}
	if f.From != nil {
		q = q.Where("created_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("created_at <= ?", *f.To)
	}
	var logs []models.ActivityLog
	err := q.Limit(f.Limit).Find(&logs).Error
	return logs, err
}

type ProjectReport struct {
	TotalItems      int64            `json:"total_items"`
	DoneItems       int64            `json:"done_items"`
	OpenBugs        int64            `json:"open_bugs"`
	ActiveSprint    *models.Sprint   `json:"active_sprint,omitempty"`
	StoryPointsDone int              `json:"story_points_done"`
	ByStatus        map[string]int64 `json:"by_status"`
	ByType          map[string]int64 `json:"by_type"`
	TeamSize        int64            `json:"team_size"`
	VelocityAvg     float64          `json:"velocity_avg"`
}

func (s *Service) ProjectReport(projectID uint) (*ProjectReport, error) {
	rep := &ProjectReport{ByStatus: map[string]int64{}, ByType: map[string]int64{}}
	s.DB.Model(&models.WorkItem{}).Where("project_id = ?", projectID).Count(&rep.TotalItems)
	s.DB.Model(&models.WorkItem{}).Where("project_id = ? AND status = ?", projectID, models.StatusDone).Count(&rep.DoneItems)
	s.DB.Model(&models.WorkItem{}).Where("project_id = ? AND type = ? AND status != ?", projectID, models.TypeBug, models.StatusDone).Count(&rep.OpenBugs)
	s.DB.Model(&models.ProjectMember{}).Where("project_id = ?", projectID).Count(&rep.TeamSize)

	var sprint models.Sprint
	if err := s.DB.Where("project_id = ? AND status = ?", projectID, models.SprintActive).First(&sprint).Error; err == nil {
		rep.ActiveSprint = &sprint
	}

	s.DB.Model(&models.WorkItem{}).Where("project_id = ? AND status = ?", projectID, models.StatusDone).
		Select("COALESCE(SUM(story_points),0)").Scan(&rep.StoryPointsDone)

	for _, st := range []models.WorkItemStatus{
		models.StatusBacklog, models.StatusTodo, models.StatusInProgress,
		models.StatusCodeReview, models.StatusTesting, models.StatusDone,
	} {
		var c int64
		s.DB.Model(&models.WorkItem{}).Where("project_id = ? AND status = ?", projectID, st).Count(&c)
		rep.ByStatus[string(st)] = c
	}
	for _, t := range []models.WorkItemType{models.TypeEpic, models.TypeStory, models.TypeTask, models.TypeBug} {
		var c int64
		s.DB.Model(&models.WorkItem{}).Where("project_id = ? AND type = ?", projectID, t).Count(&c)
		rep.ByType[string(t)] = c
	}

	vel, _ := s.BuildVelocity(projectID, 4)
	if vel != nil {
		rep.VelocityAvg = vel.Average
	}
	return rep, nil
}

type AdminReport struct {
	Organizations   int64            `json:"organizations"`
	Users           int64            `json:"users"`
	Admins          int64            `json:"admins"`
	Projects        int64            `json:"projects"`
	ActiveSprints   int64            `json:"active_sprints"`
	OpenBugs        int64            `json:"open_bugs"`
	TeamAssignments int64            `json:"team_assignments"`
	ScrumMasters    int64            `json:"scrum_masters"`
	UsersByRole     map[string]int64 `json:"users_by_system_role"`
}

func (s *Service) CreateUser(name, email, password string, systemRole models.SystemRole) (*models.User, error) {
	if systemRole == "" {
		systemRole = models.SystemRoleMember
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := models.User{
		Name: name, Email: email, PasswordHash: hash, SystemRole: systemRole,
	}
	if err := s.DB.Create(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Service) ListUsers() ([]models.User, error) {
	var users []models.User
	err := s.DB.Order("id asc").Find(&users).Error
	return users, err
}

func (s *Service) ListAllOrganizations() ([]models.Organization, error) {
	var orgs []models.Organization
	err := s.DB.Preload("Members.User").Preload("Projects").Order("id asc").Find(&orgs).Error
	return orgs, err
}

func (s *Service) UpdateOrgMemberRole(memberID uint, role models.Role) (*models.OrgMember, error) {
	var m models.OrgMember
	if err := s.DB.First(&m, memberID).Error; err != nil {
		return nil, err
	}
	m.Role = role
	if err := s.DB.Save(&m).Error; err != nil {
		return nil, err
	}
	s.DB.Preload("User").First(&m, m.ID)
	return &m, nil
}

func (s *Service) RemoveOrgMember(memberID uint) error {
	return s.DB.Delete(&models.OrgMember{}, memberID).Error
}

func (s *Service) UpdateProjectMemberRole(memberID, actorID uint, role models.Role) (*models.ProjectMember, error) {
	var m models.ProjectMember
	if err := s.DB.First(&m, memberID).Error; err != nil {
		return nil, err
	}
	m.Role = role
	if err := s.DB.Save(&m).Error; err != nil {
		return nil, err
	}
	s.Notify(m.UserID, "Role updated", fmt.Sprintf("Your project role is now %s", role), fmt.Sprintf("/#/projects/%d", m.ProjectID))
	s.DB.Preload("User").First(&m, m.ID)
	name := fmt.Sprintf("user #%d", m.UserID)
	if m.User != nil {
		name = m.User.Name
	}
	s.LogActivity(m.ProjectID, actorID, models.AuditPermissionChange, "permission", m.ID,
		fmt.Sprintf("Changed role of %s to %s", name, role))
	return &m, nil
}

func (s *Service) RemoveProjectMember(memberID, actorID uint) error {
	var m models.ProjectMember
	if err := s.DB.Preload("User").First(&m, memberID).Error; err != nil {
		return err
	}
	if err := s.DB.Delete(&m).Error; err != nil {
		return err
	}
	name := fmt.Sprintf("user #%d", m.UserID)
	if m.User != nil {
		name = m.User.Name
	}
	s.LogActivity(m.ProjectID, actorID, models.AuditPermissionChange, "permission", m.ID,
		fmt.Sprintf("Removed %s (%s)", name, m.Role))
	return nil
}

func (s *Service) AssignScrumMaster(projectID, userID, actorID uint) (*models.ProjectMember, error) {
	var existing models.ProjectMember
	err := s.DB.Where("project_id = ? AND user_id = ?", projectID, userID).First(&existing).Error
	if err == nil {
		existing.Role = models.RoleScrumMaster
		if err := s.DB.Save(&existing).Error; err != nil {
			return nil, err
		}
		s.Notify(userID, "Assigned as Scrum Master", fmt.Sprintf("You are now Scrum Master for project #%d", projectID), fmt.Sprintf("/#/projects/%d", projectID))
		s.DB.Preload("User").First(&existing, existing.ID)
		name := fmt.Sprintf("user #%d", userID)
		if existing.User != nil {
			name = existing.User.Name
		}
		s.LogActivity(projectID, actorID, models.AuditPermissionChange, "permission", existing.ID,
			fmt.Sprintf("Assigned Scrum Master: %s", name))
		return &existing, nil
	}
	return s.AddProjectMemberAudit(projectID, userID, actorID, models.RoleScrumMaster)
}

func (s *Service) AdminReport() (*AdminReport, error) {
	rep := &AdminReport{UsersByRole: map[string]int64{}}
	s.DB.Model(&models.Organization{}).Count(&rep.Organizations)
	s.DB.Model(&models.User{}).Count(&rep.Users)
	s.DB.Model(&models.User{}).Where("system_role = ?", models.SystemRoleAdmin).Count(&rep.Admins)
	s.DB.Model(&models.Project{}).Count(&rep.Projects)
	s.DB.Model(&models.Sprint{}).Where("status = ?", models.SprintActive).Count(&rep.ActiveSprints)
	s.DB.Model(&models.WorkItem{}).Where("type = ? AND status != ?", models.TypeBug, models.StatusDone).Count(&rep.OpenBugs)
	s.DB.Model(&models.ProjectMember{}).Count(&rep.TeamAssignments)
	s.DB.Model(&models.ProjectMember{}).Where("role = ?", models.RoleScrumMaster).Count(&rep.ScrumMasters)

	for _, role := range []models.SystemRole{models.SystemRoleAdmin, models.SystemRoleMember} {
		var c int64
		s.DB.Model(&models.User{}).Where("system_role = ?", role).Count(&c)
		rep.UsersByRole[string(role)] = c
	}
	return rep, nil
}
