package services_test

import (
	"testing"
	"time"

	"github.com/agilesprint/scrum-master/internal/auth"
	"github.com/agilesprint/scrum-master/internal/database"
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/services"
)

func TestSprintLifecycleAndCharts(t *testing.T) {
	db, err := database.Connect("sqlite", "", "file:testagile?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	svc := services.New(db)

	hash, _ := auth.HashPassword("x")
	u := models.User{Email: "t@test.com", Name: "Tester", PasswordHash: hash}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	org, err := svc.CreateOrganization("Test Org", "desc", u.ID)
	if err != nil {
		t.Fatal(err)
	}
	proj, err := svc.CreateProject(org.ID, "Portal", "PRT", "desc", models.BoardScrum, u.ID, models.RoleScrumMaster)
	if err != nil {
		t.Fatal(err)
	}

	start := time.Now().AddDate(0, 0, -3)
	end := time.Now().AddDate(0, 0, 11)
	sp := models.Sprint{ProjectID: proj.ID, Name: "S1", StartDate: &start, EndDate: &end, Capacity: 20}
	if err := svc.CreateSprint(&sp); err != nil {
		t.Fatal(err)
	}

	story := models.WorkItem{
		ProjectID: proj.ID, Type: models.TypeStory, Title: "Login",
		StoryPoints: 5, ReporterID: u.ID,
	}
	if err := svc.CreateWorkItem(&story); err != nil {
		t.Fatal(err)
	}
	if story.Key != "PRT-1" {
		t.Fatalf("expected key PRT-1 got %s", story.Key)
	}

	if _, err := svc.MoveToSprint(story.ID, sp.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartSprint(sp.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateWorkItemStatus(story.ID, models.StatusDone, u.ID); err != nil {
		t.Fatal(err)
	}

	var points []models.BurndownPoint
	db.Where("sprint_id = ?", sp.ID).Find(&points)
	if len(points) == 0 {
		t.Fatal("expected burndown snapshot")
	}

	board, err := svc.Board(proj.ID, &sp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(board["done"]) != 1 {
		t.Fatalf("expected 1 done item, got %d", len(board["done"]))
	}

	rep, err := svc.ProjectReport(proj.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DoneItems != 1 {
		t.Fatalf("expected 1 done, got %d", rep.DoneItems)
	}
}
