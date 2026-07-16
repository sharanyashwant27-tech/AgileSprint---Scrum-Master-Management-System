package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	APIKey string
	Model  string
}

type Assistant struct {
	Cfg Config
}

func New(cfg Config) *Assistant {
	return &Assistant{Cfg: cfg}
}

type StoryInput struct {
	Title              string
	Description        string
	AcceptanceCriteria string
	Labels             string
	Priority           string
}

type EstimateSuggestion struct {
	SuggestedPoints int      `json:"suggested_points"`
	SuggestedHours  float64  `json:"suggested_hours"`
	Confidence      string   `json:"confidence"`
	Rationale       string   `json:"rationale"`
	Source          string   `json:"source"` // heuristic | openai
	SimilarHints    []string `json:"similar_hints,omitempty"`
}

type RiskItem struct {
	Severity    string `json:"severity"` // high | medium | low
	Category    string `json:"category"`
	Title       string `json:"title"`
	Detail      string `json:"detail"`
	WorkItemID  uint   `json:"work_item_id,omitempty"`
	WorkItemKey string `json:"work_item_key,omitempty"`
}

type RiskReport struct {
	Score   int        `json:"score"` // 0-100 risk (higher = riskier)
	Level   string     `json:"level"`
	Summary string     `json:"summary"`
	Risks   []RiskItem `json:"risks"`
	Source  string     `json:"source"`
}

type SprintSummary struct {
	Headline        string   `json:"headline"`
	Summary         string   `json:"summary"`
	Wins            []string `json:"wins"`
	Risks           []string `json:"risks"`
	Recommendations []string `json:"recommendations"`
	Source          string   `json:"source"`
}

func (a *Assistant) EstimateStory(in StoryInput) EstimateSuggestion {
	text := strings.ToLower(in.Title + " " + in.Description + " " + in.AcceptanceCriteria + " " + in.Labels)
	points := 3
	hours := 4.0
	hints := []string{}

	complexity := 0
	for _, kw := range []string{"migrate", "refactor", "integration", "security", "auth", "payment", "performance", "architecture"} {
		if strings.Contains(text, kw) {
			complexity += 2
			hints = append(hints, "keyword:"+kw)
		}
	}
	for _, kw := range []string{"bug", "fix", "typo", "copy", "css", "label"} {
		if strings.Contains(text, kw) {
			complexity -= 1
		}
	}
	acLines := strings.Count(in.AcceptanceCriteria, "\n") + 1
	if strings.TrimSpace(in.AcceptanceCriteria) == "" {
		acLines = 0
	}
	complexity += acLines / 2
	descLen := len(strings.Fields(in.Description))
	if descLen > 80 {
		complexity += 2
	} else if descLen > 30 {
		complexity += 1
	}
	switch strings.ToLower(in.Priority) {
	case "highest", "high":
		complexity++
	}

	switch {
	case complexity <= 0:
		points, hours = 1, 1
	case complexity <= 2:
		points, hours = 2, 2
	case complexity <= 4:
		points, hours = 3, 4
	case complexity <= 6:
		points, hours = 5, 8
	case complexity <= 9:
		points, hours = 8, 13
	default:
		points, hours = 13, 20
	}

	out := EstimateSuggestion{
		SuggestedPoints: points,
		SuggestedHours:  hours,
		Confidence:      "medium",
		Rationale:       fmt.Sprintf("Heuristic estimate from title/description length (%d words), acceptance criteria, priority, and complexity signals.", descLen),
		Source:          "heuristic",
		SimilarHints:    hints,
	}

	if a != nil && a.Cfg.APIKey != "" {
		if llm, err := a.openaiEstimate(in); err == nil {
			return llm
		}
	}
	return out
}

func (a *Assistant) DetectRisks(blocked int, overdue int, unassigned int, openBugs int, progressPct float64, avgCycleDays float64) RiskReport {
	risks := []RiskItem{}
	score := 0
	if blocked > 0 {
		score += blocked * 15
		risks = append(risks, RiskItem{Severity: "high", Category: "blockers", Title: "Blocked work", Detail: fmt.Sprintf("%d item(s) marked blocked", blocked)})
	}
	if overdue > 0 {
		score += overdue * 10
		risks = append(risks, RiskItem{Severity: "high", Category: "schedule", Title: "Overdue sprint work", Detail: fmt.Sprintf("%d item(s) still open near/after sprint end", overdue)})
	}
	if unassigned > 0 {
		score += unassigned * 5
		risks = append(risks, RiskItem{Severity: "medium", Category: "ownership", Title: "Unassigned items", Detail: fmt.Sprintf("%d sprint item(s) have no assignee", unassigned)})
	}
	if openBugs > 0 {
		score += openBugs * 8
		risks = append(risks, RiskItem{Severity: "medium", Category: "quality", Title: "Open bugs", Detail: fmt.Sprintf("%d open bug(s) in scope", openBugs)})
	}
	if progressPct < 35 {
		score += 20
		risks = append(risks, RiskItem{Severity: "high", Category: "delivery", Title: "Low completion", Detail: fmt.Sprintf("Only %.0f%% of sprint scope is done", progressPct)})
	} else if progressPct < 60 {
		score += 10
		risks = append(risks, RiskItem{Severity: "medium", Category: "delivery", Title: "Behind pace", Detail: fmt.Sprintf("%.0f%% complete — watch remaining capacity", progressPct)})
	}
	if avgCycleDays > 7 {
		score += 10
		risks = append(risks, RiskItem{Severity: "low", Category: "flow", Title: "Long cycle time", Detail: fmt.Sprintf("Average cycle time ≈ %.1f days", avgCycleDays)})
	}
	if score > 100 {
		score = 100
	}
	level := "low"
	switch {
	case score >= 60:
		level = "high"
	case score >= 30:
		level = "medium"
	}
	summary := fmt.Sprintf("Sprint risk score %d/100 (%s). %d signal(s) detected.", score, level, len(risks))
	if len(risks) == 0 {
		summary = "No significant risk signals detected. Sprint looks healthy."
	}
	return RiskReport{Score: score, Level: level, Summary: summary, Risks: risks, Source: "heuristic"}
}

func (a *Assistant) SummarizeSprint(name, goal string, committed, completed, remaining, bugs, blocked int, progress float64) SprintSummary {
	wins := []string{}
	risks := []string{}
	recs := []string{}
	if completed > 0 {
		wins = append(wins, fmt.Sprintf("Completed %d of %d committed items (%.0f%%).", completed, committed, progress))
	}
	if bugs == 0 {
		wins = append(wins, "No open bugs in the active sprint scope.")
	}
	if blocked > 0 {
		risks = append(risks, fmt.Sprintf("%d blocked item(s) need unblocking.", blocked))
		recs = append(recs, "Run a focused blocker review in the next standup.")
	}
	if remaining > committed/2 && progress < 50 {
		risks = append(risks, "More than half the sprint scope remains.")
		recs = append(recs, "Consider descaling lower-priority stories with the Product Owner.")
	}
	if progress >= 70 {
		wins = append(wins, "Delivery pace is strong — on track for sprint goal.")
		recs = append(recs, "Protect focus time and avoid late scope additions.")
	} else if progress < 35 {
		recs = append(recs, "Re-prioritize the sprint backlog and clarify acceptance criteria.")
	}
	if goal != "" {
		recs = append(recs, "Revisit the sprint goal: "+goal)
	}
	if len(wins) == 0 {
		wins = append(wins, "Sprint is underway — keep updating the board daily.")
	}
	if len(recs) == 0 {
		recs = append(recs, "Continue daily standups and keep the board current.")
	}
	summary := fmt.Sprintf("%s — %d done, %d remaining, %d bugs, %d blocked.", name, completed, remaining, bugs, blocked)
	out := SprintSummary{
		Headline:        fmt.Sprintf("%s at %.0f%% complete", name, progress),
		Summary:         summary,
		Wins:            wins,
		Risks:           risks,
		Recommendations: recs,
		Source:          "heuristic",
	}
	if a != nil && a.Cfg.APIKey != "" {
		if llm, err := a.openaiSummary(name, goal, committed, completed, remaining, bugs, blocked, progress); err == nil {
			return llm
		}
	}
	return out
}

func (a *Assistant) openaiEstimate(in StoryInput) (EstimateSuggestion, error) {
	prompt := fmt.Sprintf(`Estimate agile story points (Fibonacci 1-13) and hours for this story. Reply JSON only: {"suggested_points":n,"suggested_hours":n,"confidence":"low|medium|high","rationale":"..."}
Title: %s
Description: %s
Acceptance: %s
Priority: %s`, in.Title, in.Description, in.AcceptanceCriteria, in.Priority)
	raw, err := a.chat(prompt)
	if err != nil {
		return EstimateSuggestion{}, err
	}
	var out EstimateSuggestion
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return EstimateSuggestion{}, err
	}
	out.Source = "openai"
	if out.SuggestedPoints <= 0 {
		out.SuggestedPoints = 3
	}
	return out, nil
}

func (a *Assistant) openaiSummary(name, goal string, committed, completed, remaining, bugs, blocked int, progress float64) (SprintSummary, error) {
	prompt := fmt.Sprintf(`Write a concise sprint summary for Scrum Masters. Reply JSON only: {"headline":"...","summary":"...","wins":["..."],"risks":["..."],"recommendations":["..."]}
Sprint: %s
Goal: %s
Committed: %d Completed: %d Remaining: %d Bugs: %d Blocked: %d Progress: %.0f%%`,
		name, goal, committed, completed, remaining, bugs, blocked, progress)
	raw, err := a.chat(prompt)
	if err != nil {
		return SprintSummary{}, err
	}
	var out SprintSummary
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return SprintSummary{}, err
	}
	out.Source = "openai"
	return out, nil
}

func (a *Assistant) chat(prompt string) (string, error) {
	model := a.Cfg.Model
	if model == "" {
		model = "gpt-4o-mini"
	}
	body, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are an agile coach assistant. Be concise and practical."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.3,
	})
	req, err := http.NewRequest(http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+a.Cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai %s: %s", resp.Status, string(data))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty openai response")
	}
	return parsed.Choices[0].Message.Content, nil
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			return s[i : j+1]
		}
	}
	return s
}
