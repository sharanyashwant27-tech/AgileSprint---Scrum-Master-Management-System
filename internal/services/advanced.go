package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/ai"
	"github.com/agilesprint/scrum-master/internal/models"
)

type SprintHealth struct {
	SprintID      uint     `json:"sprint_id"`
	SprintName    string   `json:"sprint_name"`
	Score         int      `json:"score"` // 0-100 healthy
	Label         string   `json:"label"`
	CSS           string   `json:"css"`
	ProgressPct   float64  `json:"progress_pct"`
	Committed     int      `json:"committed"`
	Completed     int      `json:"completed"`
	Remaining     int      `json:"remaining"`
	Blocked       int      `json:"blocked"`
	OpenBugs      int      `json:"open_bugs"`
	Unassigned    int      `json:"unassigned"`
	DaysRemaining int      `json:"days_remaining"`
	Factors       []string `json:"factors"`
}

func (s *Service) ComputeSprintHealth(projectID uint, sprintID uint) (*SprintHealth, error) {
	var sprint models.Sprint
	if sprintID > 0 {
		if err := s.DB.First(&sprint, sprintID).Error; err != nil {
			return nil, err
		}
	} else {
		if err := s.DB.Where("project_id = ? AND status = ?", projectID, models.SprintActive).
			Order("id desc").First(&sprint).Error; err != nil {
			return &SprintHealth{Label: "No active sprint", CSS: "text-bg-secondary", Score: 0}, nil
		}
	}
	items, err := s.SprintBacklog(sprint.ID)
	if err != nil {
		return nil, err
	}
	h := &SprintHealth{
		SprintID: sprint.ID, SprintName: sprint.Name, Factors: []string{},
	}
	for _, it := range items {
		h.Committed++
		if it.Status == models.StatusDone {
			h.Completed++
		} else {
			h.Remaining++
		}
		if it.Blocked {
			h.Blocked++
		}
		if it.Type == models.TypeBug && it.Status != models.StatusDone {
			h.OpenBugs++
		}
		if it.AssigneeID == nil && it.Status != models.StatusDone {
			h.Unassigned++
		}
	}
	if h.Committed > 0 {
		h.ProgressPct = float64(h.Completed) * 100 / float64(h.Committed)
	}
	if sprint.EndDate != nil {
		h.DaysRemaining = int(time.Until(*sprint.EndDate).Hours() / 24)
	}

	score := 100
	if h.Blocked > 0 {
		score -= h.Blocked * 18
		h.Factors = append(h.Factors, fmt.Sprintf("%d blocked item(s)", h.Blocked))
	}
	if h.OpenBugs > 0 {
		score -= h.OpenBugs * 8
		h.Factors = append(h.Factors, fmt.Sprintf("%d open bugs", h.OpenBugs))
	}
	if h.Unassigned > 0 {
		score -= h.Unassigned * 4
		h.Factors = append(h.Factors, fmt.Sprintf("%d unassigned", h.Unassigned))
	}
	if h.ProgressPct >= 70 {
		score += 5
		h.Factors = append(h.Factors, "strong completion pace")
	} else if h.ProgressPct < 35 && h.Committed > 0 {
		score -= 20
		h.Factors = append(h.Factors, "low completion rate")
	} else if h.ProgressPct < 60 && h.Committed > 0 {
		score -= 8
		h.Factors = append(h.Factors, "moderate completion rate")
	}
	if h.DaysRemaining < 0 {
		score -= 25
		h.Factors = append(h.Factors, "sprint end date passed")
	} else if h.DaysRemaining <= 2 && h.ProgressPct < 80 {
		score -= 12
		h.Factors = append(h.Factors, "nearing end with unfinished work")
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	h.Score = score
	switch {
	case h.Blocked > 0 || score < 40:
		h.Label, h.CSS = "At risk", "text-bg-danger"
	case score < 65:
		h.Label, h.CSS = "Watch", "text-bg-warning"
	default:
		h.Label, h.CSS = "Healthy", "text-bg-success"
	}
	return h, nil
}

type CalendarEvent struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Type    string    `json:"type"` // sprint | standup | leave | review | retro
	AllDay  bool      `json:"all_day"`
	Link    string    `json:"link,omitempty"`
	Details string    `json:"details,omitempty"`
}

func (s *Service) ProjectCalendar(projectID uint, from, to time.Time) ([]CalendarEvent, error) {
	var events []CalendarEvent
	var sprints []models.Sprint
	_ = s.DB.Where("project_id = ?", projectID).Find(&sprints)
	for _, sp := range sprints {
		if sp.StartDate != nil {
			end := sp.StartDate.Add(24 * time.Hour)
			if sp.EndDate != nil {
				end = *sp.EndDate
			}
			events = append(events, CalendarEvent{
				ID: fmt.Sprintf("sprint-%d", sp.ID), Title: sp.Name,
				Start: *sp.StartDate, End: end, Type: "sprint", AllDay: true,
				Details: sp.Goal, Link: fmt.Sprintf("/#/projects/%d/sprints", projectID),
			})
			if sp.EndDate != nil {
				events = append(events, CalendarEvent{
					ID: fmt.Sprintf("review-%d", sp.ID), Title: "Sprint Review · " + sp.Name,
					Start: *sp.EndDate, End: sp.EndDate.Add(2 * time.Hour), Type: "review",
					Link: fmt.Sprintf("/#/projects/%d/review", projectID),
				})
				events = append(events, CalendarEvent{
					ID: fmt.Sprintf("retro-%d", sp.ID), Title: "Retrospective · " + sp.Name,
					Start: sp.EndDate.Add(2 * time.Hour), End: sp.EndDate.Add(3 * time.Hour), Type: "retro",
					Link: fmt.Sprintf("/#/projects/%d/retro", projectID),
				})
			}
		}
	}
	var standups []models.DailyStandup
	q := s.DB.Where("project_id = ?", projectID)
	if !from.IsZero() {
		q = q.Where("date >= ?", from)
	}
	if !to.IsZero() {
		q = q.Where("date <= ?", to)
	}
	_ = q.Find(&standups)
	for _, su := range standups {
		events = append(events, CalendarEvent{
			ID: fmt.Sprintf("standup-%d", su.ID), Title: "Daily Standup",
			Start: su.Date, End: su.Date.Add(30 * time.Minute), Type: "standup",
			Details: su.Notes, Link: fmt.Sprintf("/#/projects/%d/standups", projectID),
		})
	}
	var teams []models.Team
	_ = s.DB.Where("project_id = ?", projectID).Find(&teams)
	for _, t := range teams {
		var leaves []models.LeaveEntry
		lq := s.DB.Where("team_id = ?", t.ID).Preload("User")
		if !from.IsZero() {
			lq = lq.Where("end_date >= ?", from)
		}
		if !to.IsZero() {
			lq = lq.Where("start_date <= ?", to)
		}
		_ = lq.Find(&leaves)
		for _, lv := range leaves {
			name := "Team member"
			if lv.User != nil {
				name = lv.User.Name
			}
			events = append(events, CalendarEvent{
				ID: fmt.Sprintf("leave-%d", lv.ID), Title: "Leave · " + name,
				Start: lv.StartDate, End: lv.EndDate.Add(24 * time.Hour), Type: "leave", AllDay: true,
				Details: string(lv.LeaveType) + " — " + lv.Notes,
			})
		}
	}
	return events, nil
}

func (s *Service) CalendarICS(projectID uint) (string, error) {
	events, err := s.ProjectCalendar(projectID, time.Now().AddDate(0, -1, 0), time.Now().AddDate(0, 3, 0))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//AgileSprint//EN\r\nCALSCALE:GREGORIAN\r\n")
	for _, e := range events {
		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString("UID:" + e.ID + "@agilesprint\r\n")
		b.WriteString("SUMMARY:" + icsEscape(e.Title) + "\r\n")
		if e.AllDay {
			b.WriteString("DTSTART;VALUE=DATE:" + e.Start.UTC().Format("20060102") + "\r\n")
			b.WriteString("DTEND;VALUE=DATE:" + e.End.UTC().Format("20060102") + "\r\n")
		} else {
			b.WriteString("DTSTART:" + e.Start.UTC().Format("20060102T150405Z") + "\r\n")
			b.WriteString("DTEND:" + e.End.UTC().Format("20060102T150405Z") + "\r\n")
		}
		if e.Details != "" {
			b.WriteString("DESCRIPTION:" + icsEscape(e.Details) + "\r\n")
		}
		b.WriteString("END:VEVENT\r\n")
	}
	b.WriteString("END:VCALENDAR\r\n")
	return b.String(), nil
}

func icsEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func (s *Service) GetIntegrationSettings(projectID uint) (*models.IntegrationSettings, error) {
	var st models.IntegrationSettings
	if err := s.DB.Where("project_id = ?", projectID).First(&st).Error; err != nil {
		st = models.IntegrationSettings{ProjectID: projectID, EmailEnabled: true, CalendarFeed: true}
		_ = s.DB.Create(&st).Error
	}
	return &st, nil
}

func (s *Service) SaveIntegrationSettings(projectID uint, slack, teams string, emailEnabled, calendarFeed bool) (*models.IntegrationSettings, error) {
	st, _ := s.GetIntegrationSettings(projectID)
	st.SlackWebhook = slack
	st.TeamsWebhook = teams
	st.EmailEnabled = emailEnabled
	st.CalendarFeed = calendarFeed
	if err := s.DB.Save(st).Error; err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Service) ListRolesWithPermissions() ([]map[string]any, error) {
	var roles []models.RoleDef
	if err := s.DB.Order("id asc").Find(&roles).Error; err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, r := range roles {
		var links []models.RolePermission
		_ = s.DB.Where("role_id = ?", r.ID).Find(&links)
		perms := []models.Permission{}
		for _, l := range links {
			var p models.Permission
			if s.DB.First(&p, l.PermissionID).Error == nil {
				perms = append(perms, p)
			}
		}
		out = append(out, map[string]any{"role": r, "permissions": perms})
	}
	return out, nil
}

func (s *Service) RoleHasPermission(roleCode, permCode string) bool {
	var role models.RoleDef
	if err := s.DB.Where("code = ?", roleCode).First(&role).Error; err != nil {
		return false
	}
	var perm models.Permission
	if err := s.DB.Where("code = ?", permCode).First(&perm).Error; err != nil {
		return false
	}
	var link models.RolePermission
	return s.DB.Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).First(&link).Error == nil
}

func (s *Service) AIEstimate(assistant *ai.Assistant, title, description, ac, labels, priority string) ai.EstimateSuggestion {
	if assistant == nil {
		assistant = ai.New(ai.Config{})
	}
	return assistant.EstimateStory(ai.StoryInput{
		Title: title, Description: description, AcceptanceCriteria: ac, Labels: labels, Priority: priority,
	})
}

func (s *Service) AISprintSummary(assistant *ai.Assistant, projectID, sprintID uint) (ai.SprintSummary, error) {
	if assistant == nil {
		assistant = ai.New(ai.Config{})
	}
	h, err := s.ComputeSprintHealth(projectID, sprintID)
	if err != nil {
		return ai.SprintSummary{}, err
	}
	var sprint models.Sprint
	_ = s.DB.First(&sprint, h.SprintID)
	return assistant.SummarizeSprint(h.SprintName, sprint.Goal, h.Committed, h.Completed, h.Remaining, h.OpenBugs, h.Blocked, h.ProgressPct), nil
}

func (s *Service) AIRiskReport(assistant *ai.Assistant, projectID, sprintID uint) (ai.RiskReport, error) {
	if assistant == nil {
		assistant = ai.New(ai.Config{})
	}
	h, err := s.ComputeSprintHealth(projectID, sprintID)
	if err != nil {
		return ai.RiskReport{}, err
	}
	overdue := 0
	if h.DaysRemaining < 0 {
		overdue = h.Remaining
	} else if h.DaysRemaining <= 2 {
		overdue = h.Remaining / 2
	}
	return assistant.DetectRisks(h.Blocked, overdue, h.Unassigned, h.OpenBugs, h.ProgressPct, 0), nil
}

// SimplePDF builds a minimal single-page PDF from plain text lines.
func SimplePDF(title string, lines []string) []byte {
	var content strings.Builder
	y := 800
	content.WriteString("BT /F1 16 Tf 50 " + fmt.Sprintf("%d", y) + " Td (" + pdfEscape(title) + ") Tj ET\n")
	y -= 28
	content.WriteString("BT /F1 10 Tf 50 " + fmt.Sprintf("%d", y) + " Td (" + pdfEscape(time.Now().Format(time.RFC822)) + ") Tj ET\n")
	y -= 24
	for _, line := range lines {
		if y < 50 {
			break
		}
		content.WriteString("BT /F1 11 Tf 50 " + fmt.Sprintf("%d", y) + " Td (" + pdfEscape(line) + ") Tj ET\n")
		y -= 16
	}
	stream := content.String()
	objects := []string{
		"1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n",
		"2 0 obj<< /Type /Pages /Kids [3 0 R] /Count 1 >>endobj\n",
		"3 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources<< /Font<< /F1 5 0 R >> >> >>endobj\n",
		fmt.Sprintf("4 0 obj<< /Length %d >>stream\n%s\nendstream\nendobj\n", len(stream), stream),
		"5 0 obj<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>endobj\n",
	}
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for _, obj := range objects {
		offsets = append(offsets, out.Len())
		out.WriteString(obj)
	}
	xref := out.Len()
	out.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objects)+1))
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i < len(offsets); i++ {
		out.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	out.WriteString(fmt.Sprintf("trailer<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref))
	return []byte(out.String())
}

func pdfEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 90 {
		s = s[:90] + "..."
	}
	return s
}
