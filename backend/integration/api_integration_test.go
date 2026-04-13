package integration_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	_ "github.com/jackc/pgx/v5/stdlib"

	"taskflow/backend/internal/auth"
	dbpkg "taskflow/backend/internal/db"
	"taskflow/backend/internal/http/handlers"
	authmw "taskflow/backend/internal/http/middleware"
	"taskflow/backend/internal/store"
)

type authResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
}

func TestRegisterAndLoginFlow(t *testing.T) {
	testEnv, ok := setupTestEnv(t)
	if !ok {
		return
	}

	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	registerBody := map[string]string{
		"name":     "Integration User",
		"email":    email,
		"password": "password123",
	}

	registerResp := doJSONRequest(t, testEnv.server.URL+"/auth/register", http.MethodPost, "", registerBody)
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, registerResp.StatusCode)
	}

	var registerPayload authResponse
	decodeJSON(t, registerResp, &registerPayload)
	if registerPayload.Token == "" {
		t.Fatal("expected token in register response")
	}

	loginResp := doJSONRequest(t, testEnv.server.URL+"/auth/login", http.MethodPost, "", map[string]string{
		"email":    email,
		"password": "password123",
	})
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, loginResp.StatusCode)
	}

	var loginPayload authResponse
	decodeJSON(t, loginResp, &loginPayload)
	if loginPayload.Token == "" {
		t.Fatal("expected token in login response")
	}
}

func TestProjectsRequireAuthorization(t *testing.T) {
	testEnv, ok := setupTestEnv(t)
	if !ok {
		return
	}

	resp := doJSONRequest(t, testEnv.server.URL+"/projects", http.MethodGet, "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.StatusCode)
	}
}

func TestProjectUpdateForbiddenForNonOwner(t *testing.T) {
	testEnv, ok := setupTestEnv(t)
	if !ok {
		return
	}

	ownerToken := registerAndLogin(t, testEnv.server.URL, "owner")
	viewerToken := registerAndLogin(t, testEnv.server.URL, "viewer")

	createProjectResp := doJSONRequest(t, testEnv.server.URL+"/projects", http.MethodPost, ownerToken, map[string]string{
		"name":        "Owner Project",
		"description": "For ownership check",
	})
	if createProjectResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, createProjectResp.StatusCode)
	}

	var createdProject struct {
		ID string `json:"id"`
	}
	decodeJSON(t, createProjectResp, &createdProject)

	forbiddenResp := doJSONRequest(t, testEnv.server.URL+"/projects/"+createdProject.ID, http.MethodPatch, viewerToken, map[string]string{
		"name": "Should Not Update",
	})
	if forbiddenResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, forbiddenResp.StatusCode)
	}
}

type testEnvironment struct {
	server *httptest.Server
}

func setupTestEnv(t *testing.T) (*testEnvironment, bool) {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL or DATABASE_URL is required for integration tests")
		return nil, false
	}

	if err := dbpkg.RunMigrations(databaseURL, "../migrations"); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	if err := resetDatabase(databaseURL); err != nil {
		t.Fatalf("reset database: %v", err)
	}

	ctx := context.Background()
	pool, err := dbpkg.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect db pool: %v", err)
	}
	t.Cleanup(pool.Close)

	dataStore := store.New(pool)
	jwtManager := auth.NewManager("integration-secret", "taskflow-test", 24*time.Hour)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.Recoverer)

	authHandler := handlers.NewAuthHandler(dataStore, jwtManager)
	projectHandler := handlers.NewProjectHandler(dataStore)
	taskHandler := handlers.NewTaskHandler(dataStore)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	r.Group(func(r chi.Router) {
		r.Use(authmw.RequireAuth(jwtManager))

		r.Get("/projects", projectHandler.ListProjects)
		r.Post("/projects", projectHandler.CreateProject)
		r.Get("/projects/{id}", projectHandler.GetProject)
		r.Patch("/projects/{id}", projectHandler.UpdateProject)
		r.Delete("/projects/{id}", projectHandler.DeleteProject)

		r.Get("/projects/{id}/tasks", taskHandler.ListProjectTasks)
		r.Post("/projects/{id}/tasks", taskHandler.CreateTask)
		r.Patch("/tasks/{id}", taskHandler.UpdateTask)
		r.Delete("/tasks/{id}", taskHandler.DeleteTask)
	})

	server := httptest.NewServer(r)
	t.Cleanup(server.Close)

	return &testEnvironment{server: server}, true
}

func resetDatabase(databaseURL string) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open sql db: %w", err)
	}
	defer db.Close()

	query := `TRUNCATE TABLE tasks, projects, users RESTART IDENTITY CASCADE;`
	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("truncate tables: %w", err)
	}

	return nil
}

func registerAndLogin(t *testing.T, baseURL string, prefix string) string {
	t.Helper()

	email := fmt.Sprintf("%s-%d@example.com", prefix, time.Now().UnixNano())
	password := "password123"

	registerResp := doJSONRequest(t, baseURL+"/auth/register", http.MethodPost, "", map[string]string{
		"name":     strings.ToUpper(prefix[:1]) + prefix[1:] + " User",
		"email":    email,
		"password": password,
	})
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("register failed for %s: %d", prefix, registerResp.StatusCode)
	}

	var payload authResponse
	decodeJSON(t, registerResp, &payload)
	if payload.Token == "" {
		t.Fatalf("register token missing for %s", prefix)
	}

	return payload.Token
}

func doJSONRequest(t *testing.T, url string, method string, token string, body any) *http.Response {
	t.Helper()

	var payload []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		payload = encoded
	}

	req, err := http.NewRequest(method, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	t.Cleanup(func() {
		_ = resp.Body.Close()
	})

	return resp
}

func decodeJSON(t *testing.T, resp *http.Response, target any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}
