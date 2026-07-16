package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/agilesprint/scrum-master/configs"
	"github.com/agilesprint/scrum-master/internal/database"
	"github.com/agilesprint/scrum-master/internal/handlers"
	"github.com/agilesprint/scrum-master/internal/seed"
	"github.com/agilesprint/scrum-master/internal/websocket"
	"github.com/gin-gonic/gin"
)

func TestAPISmoke(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := database.Connect("sqlite", "", "file:apitest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	seed.Run(db)
	cfg := configs.Config{JWTSecret: "test-secret", AppBaseURL: "http://localhost"}
	api := handlers.NewAPI(db, cfg, nil, websocket.NewHub())
	staticDir, _ := filepath.Abs("../../ui")
	docsDir, _ := filepath.Abs("../../docs")
	r := api.Router(staticDir, docsDir)

	loginBody := `{"email":"scrum@agilesprint.dev","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("login status %d: %s", w.Code, w.Body.String())
	}
	var login map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	token, _ := login["token"].(string)
	if token == "" {
		t.Fatal("missing token")
	}

	authGet := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	for _, path := range []string{
		"/health",
		"/api/v1/auth/me",
		"/api/v1/organizations",
		"/api/v1/projects",
		"/api/v1/projects/1",
		"/api/v1/projects/1/backlog",
		"/api/v1/projects/1/board",
		"/api/v1/projects/1/sprints",
		"/api/v1/projects/1/members",
		"/api/v1/projects/1/report",
		"/api/v1/projects/1/velocity",
		"/api/v1/projects/1/activity",
		"/api/v1/projects/1/standups",
		"/api/v1/sprints/2/burndown",
		"/api/v1/notifications",
	} {
		w := authGet(path)
		if w.Code != 200 {
			t.Fatalf("%s => %d %s", path, w.Code, w.Body.String())
		}
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/projects/1/work-items", bytes.NewBufferString(
		`{"type":"story","title":"API smoke story","story_points":2,"priority":"medium"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 201 {
		t.Fatalf("create work item: %d %s", w.Code, w.Body.String())
	}

	// Non-admin cannot access admin reports
	w = authGet("/api/v1/admin/reports")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d", w.Code)
	}

	// Admin login
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(
		`{"email":"admin@agilesprint.dev","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("admin login: %d %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &login)
	adminToken, _ := login["token"].(string)

	adminGet := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{
		"/api/v1/admin/reports",
		"/api/v1/admin/users",
		"/api/v1/admin/organizations",
	} {
		w := adminGet(path)
		if w.Code != 200 {
			t.Fatalf("admin %s => %d %s", path, w.Code, w.Body.String())
		}
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(
		`{"name":"New Dev","email":"newdev@agilesprint.dev","password":"password123","system_role":"member"}`))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 201 {
		t.Fatalf("admin create user: %d %s", w.Code, w.Body.String())
	}

	// ---- Role-based capability checks ----
	loginAs := func(email string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(
			`{"email":"`+email+`","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		tok, _ := out["token"].(string)
		return tok
	}
	authReq := func(method, path, tok, body string) *httptest.ResponseRecorder {
		var r2 *http.Request
		if body == "" {
			r2 = httptest.NewRequest(method, path, nil)
		} else {
			r2 = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		}
		r2.Header.Set("Authorization", "Bearer "+tok)
		r2.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, r2)
		return w
	}

	devToken := loginAs("dev1@agilesprint.dev")
	poToken := loginAs("po@agilesprint.dev")

	// Developer cannot create backlog items (PO/SM only).
	if w := authReq(http.MethodPost, "/api/v1/projects/1/work-items", devToken,
		`{"type":"story","title":"dev tried","story_points":1}`); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for dev creating work item, got %d %s", w.Code, w.Body.String())
	}

	// Developer can log work on an item.
	if w := authReq(http.MethodPost, "/api/v1/work-items/2/worklogs", devToken,
		`{"hours":2,"description":"pairing"}`); w.Code != http.StatusCreated {
		t.Fatalf("dev log work: %d %s", w.Code, w.Body.String())
	}

	// Product Owner can accept a story; developer cannot.
	if w := authReq(http.MethodPost, "/api/v1/work-items/2/accept", poToken, `{"accepted":true}`); w.Code != 200 {
		t.Fatalf("po accept story: %d %s", w.Code, w.Body.String())
	}
	if w := authReq(http.MethodPost, "/api/v1/work-items/2/accept", devToken, `{"accepted":true}`); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for dev accepting story, got %d %s", w.Code, w.Body.String())
	}

	// Auth module: refresh token round-trip.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(
		`{"email":"po@agilesprint.dev","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var poLogin map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &poLogin)
	refresh, _ := poLogin["refresh_token"].(string)
	if refresh == "" {
		t.Fatal("expected refresh_token on login")
	}
	if w := authReq(http.MethodPost, "/api/v1/auth/refresh", "", `{"refresh_token":"`+refresh+`"}`); w.Code != 200 {
		t.Fatalf("refresh token: %d %s", w.Code, w.Body.String())
	}

	// Project module: edit + archive (SM), comments + attachments (any member).
	smToken := loginAs("scrum@agilesprint.dev")
	if w := authReq(http.MethodPatch, "/api/v1/projects/1", smToken,
		`{"name":"Customer Portal","description":"Updated portal","board_type":"scrum"}`); w.Code != 200 {
		t.Fatalf("edit project: %d %s", w.Code, w.Body.String())
	}
	if w := authReq(http.MethodPost, "/api/v1/projects/1/product-owners", smToken,
		`{"email":"po@agilesprint.dev"}`); w.Code != 200 {
		t.Fatalf("assign PO: %d %s", w.Code, w.Body.String())
	}
	if w := authReq(http.MethodPost, "/api/v1/work-items/2/comments", poToken,
		`{"body":"Looks good — adding AC notes"}`); w.Code != http.StatusCreated {
		t.Fatalf("add comment: %d %s", w.Code, w.Body.String())
	}
	if w := authReq(http.MethodPost, "/api/v1/work-items/2/attachments", poToken,
		`{"filename":"mockup.png","url":"https://example.com/mockup.png","content_type":"image/png"}`); w.Code != http.StatusCreated {
		t.Fatalf("add attachment: %d %s", w.Code, w.Body.String())
	}
	if w := authReq(http.MethodPost, "/api/v1/projects/1/work-items", poToken,
		`{"type":"story","title":"AC story","story_points":3,"priority":"high","labels":"ux","acceptance_criteria":"Given X When Y Then Z"}`); w.Code != http.StatusCreated {
		t.Fatalf("create story with AC: %d %s", w.Code, w.Body.String())
	}
}
