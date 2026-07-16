package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/agilesprint/scrum-master/internal/middleware"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/gin-gonic/gin"
)

type searchResult struct {
	ID          uint   `json:"id"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle,omitempty"`
	ProjectID   uint   `json:"project_id,omitempty"`
	ProjectName string `json:"project_name,omitempty"`
	EntityID    uint   `json:"entity_id,omitempty"`
}

type searchResponse struct {
	Query   string                    `json:"query"`
	Total   int                       `json:"total"`
	Results []searchResult            `json:"results"`
	ByType  map[string][]searchResult `json:"by_type"`
}

// GlobalSearch searches only data visible through the caller's project memberships.
func (a *API) GlobalSearch(c *gin.Context) {
	cl := middleware.Claims(c)
	q := strings.TrimSpace(c.Query("q"))
	if len(q) < 2 {
		c.JSON(http.StatusOK, searchResponse{
			Query: q, Results: []searchResult{}, ByType: emptySearchGroups(),
		})
		return
	}

	limit := 10
	if n, err := strconv.Atoi(c.Query("limit")); err == nil && n > 0 && n <= 50 {
		limit = n
	}

	projectIDs, err := a.searchableProjectIDs(cl.UserID, cl.SystemRole == models.SystemRoleAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(projectIDs) == 0 {
		c.JSON(http.StatusOK, searchResponse{
			Query: q, Results: []searchResult{}, ByType: emptySearchGroups(),
		})
		return
	}

	like := "%" + strings.ToLower(q) + "%"
	byType := emptySearchGroups()

	var projects []models.Project
	a.DB.Where("id IN ? AND (LOWER(name) LIKE ? OR LOWER(key) LIKE ? OR LOWER(description) LIKE ?)",
		projectIDs, like, like, like).Limit(limit).Find(&projects)
	projectNames := make(map[uint]string, len(projects))
	for _, p := range projects {
		projectNames[p.ID] = p.Name
		byType["project"] = append(byType["project"], searchResult{
			ID: p.ID, EntityID: p.ID, Type: "project", Title: p.Name,
			Subtitle: p.Key + " · " + p.Description, ProjectID: p.ID, ProjectName: p.Name,
		})
	}

	// Load all visible project names for labels on non-project results.
	var visibleProjects []models.Project
	a.DB.Select("id", "name").Where("id IN ?", projectIDs).Find(&visibleProjects)
	for _, p := range visibleProjects {
		projectNames[p.ID] = p.Name
	}

	var items []models.WorkItem
	a.DB.Where("project_id IN ? AND type IN ? AND (LOWER(title) LIKE ? OR LOWER(key) LIKE ? OR LOWER(description) LIKE ? OR LOWER(labels) LIKE ?)",
		projectIDs, []models.WorkItemType{models.TypeStory, models.TypeTask}, like, like, like, like).
		Preload("Assignee").Limit(limit * 2).Find(&items)
	for _, it := range items {
		kind := string(it.Type)
		assignee := "Unassigned"
		if it.Assignee != nil {
			assignee = it.Assignee.Name
		}
		byType[kind] = append(byType[kind], searchResult{
			ID: it.ID, EntityID: it.ID, Type: kind, Title: it.Key + " · " + it.Title,
			Subtitle:  string(it.Status) + " · " + assignee,
			ProjectID: it.ProjectID, ProjectName: projectNames[it.ProjectID],
		})
	}

	var sprints []models.Sprint
	a.DB.Where("project_id IN ? AND (LOWER(name) LIKE ? OR LOWER(goal) LIKE ?)",
		projectIDs, like, like).Limit(limit).Find(&sprints)
	for _, sp := range sprints {
		byType["sprint"] = append(byType["sprint"], searchResult{
			ID: sp.ID, EntityID: sp.ID, Type: "sprint", Title: sp.Name,
			Subtitle:  string(sp.Status) + " · " + sp.Goal,
			ProjectID: sp.ProjectID, ProjectName: projectNames[sp.ProjectID],
		})
	}

	type commentRow struct {
		models.Comment
		ProjectID uint
		ItemKey   string
		ItemTitle string
	}
	var comments []commentRow
	a.DB.Table("comments").
		Select("comments.*, work_items.project_id, work_items.key AS item_key, work_items.title AS item_title").
		Joins("JOIN work_items ON work_items.id = comments.work_item_id").
		Where("work_items.project_id IN ? AND LOWER(comments.body) LIKE ?", projectIDs, like).
		Preload("Author").Limit(limit).Scan(&comments)
	for _, row := range comments {
		author := "User"
		var user models.User
		if a.DB.Select("id", "name").First(&user, row.AuthorID).Error == nil {
			author = user.Name
		}
		byType["comment"] = append(byType["comment"], searchResult{
			ID: row.ID, EntityID: row.WorkItemID, Type: "comment",
			Title:     row.ItemKey + " · " + row.ItemTitle,
			Subtitle:  author + ": " + truncateSearch(row.Body, 120),
			ProjectID: row.ProjectID, ProjectName: projectNames[row.ProjectID],
		})
	}

	// User results are restricted to users sharing at least one visible project.
	var users []models.User
	a.DB.Distinct("users.*").Table("users").
		Joins("JOIN project_members ON project_members.user_id = users.id").
		Where("project_members.project_id IN ? AND (LOWER(users.name) LIKE ? OR LOWER(users.email) LIKE ?)",
			projectIDs, like, like).Limit(limit).Find(&users)
	for _, u := range users {
		byType["user"] = append(byType["user"], searchResult{
			ID: u.ID, EntityID: u.ID, Type: "user", Title: u.Name,
			Subtitle: u.Email,
		})
	}

	results := make([]searchResult, 0)
	for _, kind := range []string{"project", "story", "task", "user", "sprint", "comment"} {
		rows := byType[kind]
		if len(rows) > limit {
			rows = rows[:limit]
			byType[kind] = rows
		}
		results = append(results, rows...)
	}
	c.JSON(http.StatusOK, searchResponse{
		Query: q, Total: len(results), Results: results, ByType: byType,
	})
}

func (a *API) searchableProjectIDs(userID uint, admin bool) ([]uint, error) {
	var ids []uint
	if admin {
		err := a.DB.Model(&models.Project{}).Pluck("id", &ids).Error
		return ids, err
	}
	err := a.DB.Model(&models.ProjectMember{}).
		Where("user_id = ?", userID).Distinct().Pluck("project_id", &ids).Error
	return ids, err
}

func emptySearchGroups() map[string][]searchResult {
	return map[string][]searchResult{
		"project": {}, "story": {}, "task": {}, "user": {}, "sprint": {}, "comment": {},
	}
}

func truncateSearch(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
