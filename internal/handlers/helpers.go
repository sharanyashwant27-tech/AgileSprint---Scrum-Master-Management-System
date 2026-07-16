package handlers

import (
	"context"
	"strconv"

	"github.com/agilesprint/scrum-master/configs"
	"github.com/agilesprint/scrum-master/internal/ai"
	"github.com/agilesprint/scrum-master/internal/integrations"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/redisx"
	"github.com/agilesprint/scrum-master/internal/services"
	"github.com/agilesprint/scrum-master/internal/websocket"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type API struct {
	DB     *gorm.DB
	Secret string
	Svc    *services.Service
	Redis  *redisx.Client
	Hub    *websocket.Hub
	AI     *ai.Assistant
	Notify *integrations.Notifier
	Cfg    configs.Config
}

func NewAPI(db *gorm.DB, cfg configs.Config, rdb *redisx.Client, hub *websocket.Hub) *API {
	svc := services.New(db)
	assistant := ai.New(ai.Config{APIKey: cfg.OpenAIAPIKey, Model: cfg.OpenAIModel})
	notifier := integrations.New(integrations.Config{
		SMTPHost: cfg.SMTPHost, SMTPPort: cfg.SMTPPort, SMTPUser: cfg.SMTPUser,
		SMTPPassword: cfg.SMTPPassword, SMTPFrom: cfg.SMTPFrom,
		SlackWebhook: cfg.SlackWebhook, TeamsWebhook: cfg.TeamsWebhook,
		AppBaseURL: cfg.AppBaseURL,
	})
	api := &API{
		DB: db, Secret: cfg.JWTSecret, Svc: svc, Redis: rdb, Hub: hub,
		AI: assistant, Notify: notifier, Cfg: cfg,
	}
	if hub != nil {
		svc.Push = func(userID, projectID uint, n *models.Notification) {
			hub.SendToUser(userID, websocket.Event{
				Type: "notification", ProjectID: projectID, UserID: userID, Payload: n,
			})
		}
	}
	svc.Outbound = func(userID, projectID uint, title, message, link string) {
		api.dispatchOutbound(userID, projectID, title, message, link)
	}
	return api
}

func (a *API) dispatchOutbound(userID, projectID uint, title, message, link string) {
	var user models.User
	if a.DB.First(&user, userID).Error != nil {
		return
	}
	p := integrations.OutboundPayload{
		UserEmail: user.Email, UserName: user.Name,
		Title: title, Message: message, Link: link, ProjectID: projectID,
		EmailEnabled: true,
	}
	if projectID > 0 {
		if st, err := a.Svc.GetIntegrationSettings(projectID); err == nil {
			p.SlackWebhook = st.SlackWebhook
			p.TeamsWebhook = st.TeamsWebhook
			p.EmailEnabled = st.EmailEnabled
		}
	}
	a.Notify.Dispatch(p)
}

func idParam(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}

func parseUint(s string) (uint, error) {
	n, err := strconv.ParseUint(s, 10, 64)
	return uint(n), err
}

func (a *API) publish(projectID uint, eventType string, payload any) {
	ev := websocket.Event{Type: eventType, ProjectID: projectID, Payload: payload}
	if a.Hub != nil {
		a.Hub.Broadcast(ev)
	}
	if a.Redis != nil && a.Redis.Available() {
		a.Redis.Publish(context.Background(), "agilesprint:events", ev)
	}
}
