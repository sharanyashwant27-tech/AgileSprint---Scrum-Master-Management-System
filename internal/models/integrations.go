package models

import "time"

// IntegrationSettings stores outbound notification endpoints per project.
type IntegrationSettings struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ProjectID    uint      `gorm:"uniqueIndex;not null" json:"project_id"`
	SlackWebhook string    `gorm:"size:1000" json:"slack_webhook,omitempty"`
	TeamsWebhook string    `gorm:"size:1000" json:"teams_webhook,omitempty"`
	EmailEnabled bool      `gorm:"default:true" json:"email_enabled"`
	CalendarFeed bool      `gorm:"default:true" json:"calendar_feed"`
	UpdatedAt    time.Time `json:"updated_at"`
	CreatedAt    time.Time `json:"created_at"`
}

func (IntegrationSettings) TableName() string { return "integration_settings" }
