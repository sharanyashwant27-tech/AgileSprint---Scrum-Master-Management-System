package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

type Config struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	SlackWebhook string
	TeamsWebhook string
	AppBaseURL   string
}

type Notifier struct {
	Cfg Config
}

func New(cfg Config) *Notifier {
	return &Notifier{Cfg: cfg}
}

type OutboundPayload struct {
	UserEmail    string
	UserName     string
	Title        string
	Message      string
	Link         string
	ProjectID    uint
	SlackWebhook string // project override
	TeamsWebhook string // project override
	EmailEnabled bool
}

func (n *Notifier) Dispatch(p OutboundPayload) {
	if n == nil {
		return
	}
	go func() {
		defer func() { _ = recover() }()
		if p.EmailEnabled && p.UserEmail != "" {
			n.sendEmail(p)
		}
		slackURL := firstNonEmpty(p.SlackWebhook, n.Cfg.SlackWebhook)
		if slackURL != "" {
			n.sendSlack(slackURL, p)
		}
		teamsURL := firstNonEmpty(p.TeamsWebhook, n.Cfg.TeamsWebhook)
		if teamsURL != "" {
			n.sendTeams(teamsURL, p)
		}
	}()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (n *Notifier) sendEmail(p OutboundPayload) {
	if n.Cfg.SMTPHost == "" {
		log.Printf("[email:dev] to=%s subject=%q body=%q", p.UserEmail, p.Title, p.Message)
		return
	}
	addr := n.Cfg.SMTPHost + ":" + n.Cfg.SMTPPort
	from := n.Cfg.SMTPFrom
	link := p.Link
	if link != "" && !strings.HasPrefix(link, "http") && n.Cfg.AppBaseURL != "" {
		link = strings.TrimRight(n.Cfg.AppBaseURL, "/") + link
	}
	body := fmt.Sprintf("To: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n\r\n%s\r\n",
		p.UserEmail, p.Title, p.Message, link)
	var auth smtp.Auth
	if n.Cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", n.Cfg.SMTPUser, n.Cfg.SMTPPassword, n.Cfg.SMTPHost)
	}
	if err := smtp.SendMail(addr, auth, extractEmail(from), []string{p.UserEmail}, []byte(body)); err != nil {
		log.Printf("email send failed: %v", err)
	}
}

func extractEmail(from string) string {
	if i := strings.Index(from, "<"); i >= 0 {
		if j := strings.Index(from, ">"); j > i {
			return from[i+1 : j]
		}
	}
	return strings.TrimSpace(from)
}

func (n *Notifier) sendSlack(webhook string, p OutboundPayload) {
	text := fmt.Sprintf("*%s*\n%s", p.Title, p.Message)
	if p.Link != "" {
		text += "\n<" + absolutize(n.Cfg.AppBaseURL, p.Link) + "|Open>"
	}
	payload, _ := json.Marshal(map[string]string{"text": text})
	postJSON(webhook, payload)
}

func (n *Notifier) sendTeams(webhook string, p OutboundPayload) {
	card := map[string]any{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"summary":    p.Title,
		"themeColor": "198754",
		"title":      p.Title,
		"text":       p.Message,
	}
	if p.Link != "" {
		card["potentialAction"] = []map[string]any{{
			"@type": "OpenUri",
			"name":  "Open in AgileSprint",
			"targets": []map[string]string{{
				"os": "default", "uri": absolutize(n.Cfg.AppBaseURL, p.Link),
			}},
		}}
	}
	payload, _ := json.Marshal(card)
	postJSON(webhook, payload)
}

func absolutize(base, link string) string {
	if strings.HasPrefix(link, "http") {
		return link
	}
	return strings.TrimRight(base, "/") + link
}

func postJSON(url string, body []byte) {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("webhook post failed: %v", err)
		return
	}
	_ = resp.Body.Close()
}
