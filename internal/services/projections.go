package services

import (
	"github.com/agilesprint/scrum-master/internal/models"
)

func typedFieldsFrom(item *models.WorkItem) models.TypedWorkFields {
	return models.TypedWorkFields{
		ID: item.ID, ProjectID: item.ProjectID, SprintID: item.SprintID, ParentID: item.ParentID,
		Key: item.Key, Title: item.Title, Description: item.Description, Status: item.Status,
		Priority: item.Priority, StoryPoints: item.StoryPoints, EstimateHours: item.EstimateHours,
		RemainingHours: item.RemainingHours, LoggedHours: item.LoggedHours,
		AssigneeID: item.AssigneeID, ReporterID: item.ReporterID, OrderIndex: item.OrderIndex,
		Labels: item.Labels, AcceptanceCriteria: item.AcceptanceCriteria,
		Accepted: item.Accepted, Blocked: item.Blocked,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

// SyncTypedWorkItem upserts the matching epics/stories/tasks/bugs row and sprint_tasks link.
func (s *Service) SyncTypedWorkItem(item *models.WorkItem) {
	if item == nil || item.ID == 0 {
		return
	}
	fields := typedFieldsFrom(item)
	switch item.Type {
	case models.TypeEpic:
		row := models.Epic{TypedWorkFields: fields}
		_ = s.DB.Save(&row).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Story{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.TaskRow{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Bug{}).Error
	case models.TypeStory:
		row := models.Story{TypedWorkFields: fields}
		_ = s.DB.Save(&row).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Epic{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.TaskRow{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Bug{}).Error
	case models.TypeTask:
		row := models.TaskRow{TypedWorkFields: fields}
		_ = s.DB.Save(&row).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Epic{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Story{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Bug{}).Error
	case models.TypeBug:
		row := models.Bug{TypedWorkFields: fields}
		_ = s.DB.Save(&row).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Epic{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.Story{}).Error
		_ = s.DB.Where("id = ?", item.ID).Delete(&models.TaskRow{}).Error
	}

	_ = s.DB.Where("work_item_id = ?", item.ID).Delete(&models.SprintTask{}).Error
	if item.SprintID != nil && *item.SprintID > 0 {
		_ = s.DB.Create(&models.SprintTask{
			SprintID: *item.SprintID, WorkItemID: item.ID,
		}).Error
	}
}

// RemoveTypedWorkItem clears typed projections and sprint_tasks for a deleted work item.
func (s *Service) RemoveTypedWorkItem(item *models.WorkItem) {
	if item == nil || item.ID == 0 {
		return
	}
	_ = s.DB.Where("id = ?", item.ID).Delete(&models.Epic{}).Error
	_ = s.DB.Where("id = ?", item.ID).Delete(&models.Story{}).Error
	_ = s.DB.Where("id = ?", item.ID).Delete(&models.TaskRow{}).Error
	_ = s.DB.Where("id = ?", item.ID).Delete(&models.Bug{}).Error
	_ = s.DB.Where("work_item_id = ?", item.ID).Delete(&models.SprintTask{}).Error
}

// BackfillTypedTables projects all work_items into typed tables (idempotent).
func (s *Service) BackfillTypedTables() {
	var items []models.WorkItem
	if err := s.DB.Find(&items).Error; err != nil {
		return
	}
	for i := range items {
		s.SyncTypedWorkItem(&items[i])
	}
}
