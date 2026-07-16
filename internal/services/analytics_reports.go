package services

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/agilesprint/scrum-master/internal/models"
)

// GeneratedReports is the full analytics payload produced by Generate.
type GeneratedReports struct {
	GeneratedAt          time.Time               `json:"generated_at"`
	ProjectID            uint                    `json:"project_id"`
	SprintID             *uint                   `json:"sprint_id,omitempty"`
	SprintReport         *SprintReportSection    `json:"sprint_report"`
	DeveloperPerformance []DeveloperPerfRow      `json:"developer_performance"`
	StoryCompletion      *StoryCompletionSection `json:"story_completion"`
	CycleTime            *DurationSection        `json:"cycle_time"`
	LeadTime             *DurationSection        `json:"lead_time"`
	BlockedTasks         []BlockedTaskRow        `json:"blocked_tasks"`
	BugTrends            *BugTrendsSection       `json:"bug_trends"`
}

type SprintReportSection struct {
	Sprint        *models.Sprint `json:"sprint,omitempty"`
	CommittedPts  int            `json:"committed_points"`
	CompletedPts  int            `json:"completed_points"`
	RemainingPts  int            `json:"remaining_points"`
	TotalItems    int            `json:"total_items"`
	DoneItems     int            `json:"done_items"`
	AcceptedItems int            `json:"accepted_items"`
	CompletionPct float64        `json:"completion_pct"`
	ByStatus      map[string]int `json:"by_status"`
	ByType        map[string]int `json:"by_type"`
}

type DeveloperPerfRow struct {
	UserID          uint    `json:"user_id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Assigned        int     `json:"assigned"`
	Completed       int     `json:"completed"`
	StoryPointsDone int     `json:"story_points_done"`
	LoggedHours     float64 `json:"logged_hours"`
	BugsFixed       int     `json:"bugs_fixed"`
	OpenItems       int     `json:"open_items"`
}

type StoryCompletionSection struct {
	TotalStories     int            `json:"total_stories"`
	CompletedStories int            `json:"completed_stories"`
	AcceptedStories  int            `json:"accepted_stories"`
	PendingStories   int            `json:"pending_stories"`
	CompletionPct    float64        `json:"completion_pct"`
	AcceptancePct    float64        `json:"acceptance_pct"`
	ByPriority       map[string]int `json:"completed_by_priority"`
	Items            []StoryRow     `json:"items"`
}

type StoryRow struct {
	ID       uint   `json:"id"`
	Key      string `json:"key"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Points   int    `json:"story_points"`
	Accepted bool   `json:"accepted"`
	Assignee string `json:"assignee"`
	Priority string `json:"priority"`
}

type DurationSection struct {
	SampleSize  int            `json:"sample_size"`
	AverageDays float64        `json:"average_days"`
	MedianDays  float64        `json:"median_days"`
	MinDays     float64        `json:"min_days"`
	MaxDays     float64        `json:"max_days"`
	Items       []DurationItem `json:"items"`
}

type DurationItem struct {
	ID    uint    `json:"id"`
	Key   string  `json:"key"`
	Title string  `json:"title"`
	Type  string  `json:"type"`
	Days  float64 `json:"days"`
}

type BlockedTaskRow struct {
	ID       uint    `json:"id"`
	Key      string  `json:"key"`
	Title    string  `json:"title"`
	Type     string  `json:"type"`
	Status   string  `json:"status"`
	Assignee string  `json:"assignee"`
	Priority string  `json:"priority"`
	Labels   string  `json:"labels"`
	DaysOpen float64 `json:"days_open"`
}

type BugTrendsSection struct {
	TotalBugs  int            `json:"total_bugs"`
	OpenBugs   int            `json:"open_bugs"`
	ClosedBugs int            `json:"closed_bugs"`
	ByPriority map[string]int `json:"by_priority"`
	ByWeek     []BugWeekPoint `json:"by_week"`
	RecentBugs []StoryRow     `json:"recent_bugs"`
}

type BugWeekPoint struct {
	Week   string `json:"week"`
	Opened int    `json:"opened"`
	Closed int    `json:"closed"`
}

// GenerateReports builds Sprint Report, Developer Performance, Story Completion,
// Cycle Time, Lead Time, Blocked Tasks, and Bug Trends for a project.
func (s *Service) GenerateReports(projectID uint, sprintID *uint) (*GeneratedReports, error) {
	var sprint *models.Sprint
	if sprintID != nil && *sprintID > 0 {
		var sp models.Sprint
		if err := s.DB.First(&sp, *sprintID).Error; err != nil {
			return nil, err
		}
		if sp.ProjectID != projectID {
			return nil, fmt.Errorf("sprint does not belong to project")
		}
		sprint = &sp
	} else {
		var active models.Sprint
		if err := s.DB.Where("project_id = ? AND status = ?", projectID, models.SprintActive).
			Order("id desc").First(&active).Error; err == nil {
			sprint = &active
			sprintID = &active.ID
		}
	}

	q := s.DB.Where("project_id = ?", projectID).Preload("Assignee")
	if sprintID != nil && *sprintID > 0 {
		q = q.Where("sprint_id = ?", *sprintID)
	}
	var items []models.WorkItem
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}

	// Project-wide items for bug trends / developer perf when scoped to sprint still
	// need assignee totals — keep sprint-scoped for sprint report, but load all for bugs.
	var allItems []models.WorkItem
	_ = s.DB.Where("project_id = ?", projectID).Preload("Assignee").Find(&allItems)

	out := &GeneratedReports{
		GeneratedAt: time.Now(),
		ProjectID:   projectID,
		SprintID:    sprintID,
	}
	out.SprintReport = s.buildSprintReport(sprint, items)
	out.DeveloperPerformance = s.buildDeveloperPerformance(projectID, items)
	out.StoryCompletion = s.buildStoryCompletion(items)
	out.CycleTime = s.buildCycleTime(items)
	out.LeadTime = s.buildLeadTime(items)
	out.BlockedTasks = s.buildBlockedTasks(allItems)
	out.BugTrends = s.buildBugTrends(allItems)
	return out, nil
}

func (s *Service) buildSprintReport(sprint *models.Sprint, items []models.WorkItem) *SprintReportSection {
	sec := &SprintReportSection{
		Sprint:   sprint,
		ByStatus: map[string]int{},
		ByType:   map[string]int{},
	}
	for _, it := range items {
		sec.TotalItems++
		sec.CommittedPts += it.StoryPoints
		sec.ByStatus[string(models.NormalizeStatus(it.Status))]++
		sec.ByType[string(it.Type)]++
		if it.Status == models.StatusDone {
			sec.DoneItems++
			sec.CompletedPts += it.StoryPoints
			if it.Accepted {
				sec.AcceptedItems++
			}
		} else {
			sec.RemainingPts += it.StoryPoints
		}
	}
	if sec.TotalItems > 0 {
		sec.CompletionPct = math.Round(float64(sec.DoneItems)/float64(sec.TotalItems)*1000) / 10
	}
	return sec
}

func (s *Service) buildDeveloperPerformance(projectID uint, items []models.WorkItem) []DeveloperPerfRow {
	var members []models.ProjectMember
	_ = s.DB.Where("project_id = ?", projectID).Preload("User").Find(&members)
	byUser := map[uint]*DeveloperPerfRow{}
	for _, m := range members {
		name, email := "User", ""
		if m.User != nil {
			name, email = m.User.Name, m.User.Email
		}
		byUser[m.UserID] = &DeveloperPerfRow{
			UserID: m.UserID, Name: name, Email: email,
		}
	}
	for _, it := range items {
		if it.AssigneeID == nil {
			continue
		}
		row, ok := byUser[*it.AssigneeID]
		if !ok {
			name := "Unlisted"
			if it.Assignee != nil {
				name = it.Assignee.Name
			}
			row = &DeveloperPerfRow{UserID: *it.AssigneeID, Name: name}
			byUser[*it.AssigneeID] = row
		}
		row.Assigned++
		row.LoggedHours += it.LoggedHours
		if it.Status == models.StatusDone {
			row.Completed++
			row.StoryPointsDone += it.StoryPoints
			if it.Type == models.TypeBug {
				row.BugsFixed++
			}
		} else {
			row.OpenItems++
		}
	}
	out := make([]DeveloperPerfRow, 0, len(byUser))
	for _, r := range byUser {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StoryPointsDone == out[j].StoryPointsDone {
			return out[i].Completed > out[j].Completed
		}
		return out[i].StoryPointsDone > out[j].StoryPointsDone
	})
	return out
}

func (s *Service) buildStoryCompletion(items []models.WorkItem) *StoryCompletionSection {
	sec := &StoryCompletionSection{
		ByPriority: map[string]int{},
		Items:      []StoryRow{},
	}
	for _, it := range items {
		if it.Type != models.TypeStory && it.Type != models.TypeBug {
			continue
		}
		sec.TotalStories++
		assignee := "Unassigned"
		if it.Assignee != nil {
			assignee = it.Assignee.Name
		}
		row := StoryRow{
			ID: it.ID, Key: it.Key, Title: it.Title, Status: string(it.Status),
			Points: it.StoryPoints, Accepted: it.Accepted, Assignee: assignee,
			Priority: string(it.Priority),
		}
		sec.Items = append(sec.Items, row)
		if it.Status == models.StatusDone {
			sec.CompletedStories++
			sec.ByPriority[string(it.Priority)]++
			if it.Accepted {
				sec.AcceptedStories++
			}
		} else {
			sec.PendingStories++
		}
	}
	if sec.TotalStories > 0 {
		sec.CompletionPct = math.Round(float64(sec.CompletedStories)/float64(sec.TotalStories)*1000) / 10
	}
	if sec.CompletedStories > 0 {
		sec.AcceptancePct = math.Round(float64(sec.AcceptedStories)/float64(sec.CompletedStories)*1000) / 10
	}
	return sec
}

func (s *Service) buildCycleTime(items []models.WorkItem) *DurationSection {
	var days []float64
	var list []DurationItem
	for _, it := range items {
		if it.Status != models.StatusDone {
			continue
		}
		end := it.UpdatedAt
		if it.CompletedAt != nil {
			end = *it.CompletedAt
		}
		start := it.CreatedAt
		if it.StartedAt != nil {
			start = *it.StartedAt
		}
		d := end.Sub(start).Hours() / 24
		if d < 0 {
			d = 0
		}
		days = append(days, d)
		list = append(list, DurationItem{
			ID: it.ID, Key: it.Key, Title: it.Title, Type: string(it.Type), Days: math.Round(d*10) / 10,
		})
	}
	return summarizeDurations(days, list)
}

func (s *Service) buildLeadTime(items []models.WorkItem) *DurationSection {
	var days []float64
	var list []DurationItem
	for _, it := range items {
		if it.Status != models.StatusDone {
			continue
		}
		end := it.UpdatedAt
		if it.CompletedAt != nil {
			end = *it.CompletedAt
		}
		d := end.Sub(it.CreatedAt).Hours() / 24
		if d < 0 {
			d = 0
		}
		days = append(days, d)
		list = append(list, DurationItem{
			ID: it.ID, Key: it.Key, Title: it.Title, Type: string(it.Type), Days: math.Round(d*10) / 10,
		})
	}
	return summarizeDurations(days, list)
}

func summarizeDurations(days []float64, list []DurationItem) *DurationSection {
	sec := &DurationSection{SampleSize: len(days), Items: list}
	if len(days) == 0 {
		return sec
	}
	sum, min, max := 0.0, days[0], days[0]
	for _, d := range days {
		sum += d
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}
	sec.AverageDays = math.Round((sum/float64(len(days)))*10) / 10
	sec.MinDays = math.Round(min*10) / 10
	sec.MaxDays = math.Round(max*10) / 10
	sorted := append([]float64{}, days...)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		sec.MedianDays = math.Round(((sorted[mid-1]+sorted[mid])/2)*10) / 10
	} else {
		sec.MedianDays = math.Round(sorted[mid]*10) / 10
	}
	sort.Slice(sec.Items, func(i, j int) bool { return sec.Items[i].Days > sec.Items[j].Days })
	if len(sec.Items) > 20 {
		sec.Items = sec.Items[:20]
	}
	return sec
}

func (s *Service) buildBlockedTasks(items []models.WorkItem) []BlockedTaskRow {
	now := time.Now()
	out := []BlockedTaskRow{}
	for _, it := range items {
		if it.Status == models.StatusDone {
			continue
		}
		labelBlocked := strings.Contains(strings.ToLower(it.Labels), "blocked")
		if !it.Blocked && !labelBlocked {
			continue
		}
		assignee := "Unassigned"
		if it.Assignee != nil {
			assignee = it.Assignee.Name
		}
		out = append(out, BlockedTaskRow{
			ID: it.ID, Key: it.Key, Title: it.Title, Type: string(it.Type),
			Status: string(it.Status), Assignee: assignee, Priority: string(it.Priority),
			Labels: it.Labels, DaysOpen: math.Round(now.Sub(it.CreatedAt).Hours()/24*10) / 10,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DaysOpen > out[j].DaysOpen })
	return out
}

func (s *Service) buildBugTrends(items []models.WorkItem) *BugTrendsSection {
	sec := &BugTrendsSection{
		ByPriority: map[string]int{},
		ByWeek:     []BugWeekPoint{},
		RecentBugs: []StoryRow{},
	}
	weekOpened := map[string]int{}
	weekClosed := map[string]int{}
	for _, it := range items {
		if it.Type != models.TypeBug {
			continue
		}
		sec.TotalBugs++
		sec.ByPriority[string(it.Priority)]++
		y, w := it.CreatedAt.ISOWeek()
		ow := fmt.Sprintf("%d-W%02d", y, w)
		weekOpened[ow]++
		if it.Status == models.StatusDone {
			sec.ClosedBugs++
			end := it.UpdatedAt
			if it.CompletedAt != nil {
				end = *it.CompletedAt
			}
			cy, cw := end.ISOWeek()
			cwKey := fmt.Sprintf("%d-W%02d", cy, cw)
			weekClosed[cwKey]++
		} else {
			sec.OpenBugs++
		}
		assignee := "Unassigned"
		if it.Assignee != nil {
			assignee = it.Assignee.Name
		}
		sec.RecentBugs = append(sec.RecentBugs, StoryRow{
			ID: it.ID, Key: it.Key, Title: it.Title, Status: string(it.Status),
			Points: it.StoryPoints, Accepted: it.Accepted, Assignee: assignee,
			Priority: string(it.Priority),
		})
	}
	keys := map[string]struct{}{}
	for k := range weekOpened {
		keys[k] = struct{}{}
	}
	for k := range weekClosed {
		keys[k] = struct{}{}
	}
	list := make([]string, 0, len(keys))
	for k := range keys {
		list = append(list, k)
	}
	sort.Strings(list)
	if len(list) > 8 {
		list = list[len(list)-8:]
	}
	for _, k := range list {
		sec.ByWeek = append(sec.ByWeek, BugWeekPoint{
			Week: k, Opened: weekOpened[k], Closed: weekClosed[k],
		})
	}
	sort.Slice(sec.RecentBugs, func(i, j int) bool { return sec.RecentBugs[i].ID > sec.RecentBugs[j].ID })
	if len(sec.RecentBugs) > 15 {
		sec.RecentBugs = sec.RecentBugs[:15]
	}
	return sec
}
