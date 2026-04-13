package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"taskflow/backend/internal/http/middleware"
	"taskflow/backend/internal/http/response"
	"taskflow/backend/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ProjectHandler struct {
	store *store.Store
}

func NewProjectHandler(store *store.Store) *ProjectHandler {
	return &ProjectHandler{store: store}
}

func (h *ProjectHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projects, err := h.store.ListProjectsForUser(r.Context(), user.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Validation(w, map[string]string{"body": "invalid json"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		response.Validation(w, map[string]string{"name": "is required"})
		return
	}

	project, err := h.store.CreateProject(r.Context(), user.ID, req.Name, sanitizeNullableString(req.Description))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, project)
}

func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	project, tasks, err := h.store.GetProjectWithTasks(r.Context(), user.ID, projectID)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"id":          project.ID,
		"name":        project.Name,
		"description": project.Description,
		"owner_id":    project.OwnerID,
		"created_at":  project.CreatedAt,
		"tasks":       tasks,
	})
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Validation(w, map[string]string{"body": "invalid json"})
		return
	}

	if req.Name == nil && req.Description == nil {
		response.Validation(w, map[string]string{"body": "at least one field is required"})
		return
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			response.Validation(w, map[string]string{"name": "cannot be empty"})
			return
		}
		req.Name = &trimmed
	}

	project, err := h.store.UpdateProject(r.Context(), user.ID, projectID, req.Name, sanitizeNullableString(req.Description))
	if err != nil {
		handleStoreError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	err := h.store.DeleteProject(r.Context(), user.ID, projectID)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type TaskHandler struct {
	store *store.Store
}

func NewTaskHandler(store *store.Store) *TaskHandler {
	return &TaskHandler{store: store}
}

func (h *TaskHandler) ListProjectTasks(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	var status *string
	rawStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	if rawStatus != "" {
		if !isValidStatus(rawStatus) {
			response.Validation(w, map[string]string{"status": "must be one of todo, in_progress, done"})
			return
		}
		status = &rawStatus
	}

	var assigneeID *uuid.UUID
	rawAssignee := strings.TrimSpace(r.URL.Query().Get("assignee"))
	if rawAssignee != "" {
		id, err := uuid.Parse(rawAssignee)
		if err != nil {
			response.Validation(w, map[string]string{"assignee": "must be a valid uuid"})
			return
		}
		assigneeID = &id
	}

	tasks, err := h.store.ListProjectTasks(r.Context(), user.ID, projectID, status, assigneeID)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	projectID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	var req struct {
		Title       string  `json:"title"`
		Description *string `json:"description"`
		Status      string  `json:"status"`
		Priority    string  `json:"priority"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Validation(w, map[string]string{"body": "invalid json"})
		return
	}

	fields := map[string]string{}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		fields["title"] = "is required"
	}

	if req.Status == "" {
		req.Status = "todo"
	}
	if !isValidStatus(req.Status) {
		fields["status"] = "must be one of todo, in_progress, done"
	}

	if req.Priority == "" {
		req.Priority = "medium"
	}
	if !isValidPriority(req.Priority) {
		fields["priority"] = "must be one of low, medium, high"
	}

	var assigneeUUID *uuid.UUID
	if req.AssigneeID != nil && strings.TrimSpace(*req.AssigneeID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.AssigneeID))
		if err != nil {
			fields["assignee_id"] = "must be a valid uuid"
		} else {
			assigneeUUID = &parsed
		}
	}

	var dueDate *time.Time
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.DueDate))
		if err != nil {
			fields["due_date"] = "must be in YYYY-MM-DD format"
		} else {
			dueDate = &parsed
		}
	}

	if len(fields) > 0 {
		response.Validation(w, fields)
		return
	}

	task, err := h.store.CreateTask(r.Context(), user.ID, projectID, store.CreateTaskParams{
		Title:       req.Title,
		Description: sanitizeNullableString(req.Description),
		Status:      req.Status,
		Priority:    req.Priority,
		AssigneeID:  assigneeUUID,
		DueDate:     dueDate,
	})
	if err != nil {
		handleStoreError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	taskID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		Priority    *string `json:"priority"`
		AssigneeID  *string `json:"assignee_id"`
		DueDate     *string `json:"due_date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Validation(w, map[string]string{"body": "invalid json"})
		return
	}

	if req.Title == nil && req.Description == nil && req.Status == nil && req.Priority == nil && req.AssigneeID == nil && req.DueDate == nil {
		response.Validation(w, map[string]string{"body": "at least one field is required"})
		return
	}

	fields := map[string]string{}
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			fields["title"] = "cannot be empty"
		} else {
			req.Title = &trimmed
		}
	}

	if req.Status != nil && !isValidStatus(*req.Status) {
		fields["status"] = "must be one of todo, in_progress, done"
	}

	if req.Priority != nil && !isValidPriority(*req.Priority) {
		fields["priority"] = "must be one of low, medium, high"
	}

	var assigneeUUID *uuid.UUID
	if req.AssigneeID != nil && strings.TrimSpace(*req.AssigneeID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.AssigneeID))
		if err != nil {
			fields["assignee_id"] = "must be a valid uuid"
		} else {
			assigneeUUID = &parsed
		}
	}

	var dueDate *time.Time
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.DueDate))
		if err != nil {
			fields["due_date"] = "must be in YYYY-MM-DD format"
		} else {
			dueDate = &parsed
		}
	}

	if len(fields) > 0 {
		response.Validation(w, fields)
		return
	}

	task, err := h.store.UpdateTask(r.Context(), user.ID, taskID, store.UpdateTaskParams{
		Title:       req.Title,
		Description: sanitizeNullableString(req.Description),
		Status:      req.Status,
		Priority:    req.Priority,
		AssigneeID:  assigneeUUID,
		DueDate:     dueDate,
	})
	if err != nil {
		handleStoreError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	taskID, ok := parseUUIDParam(w, chi.URLParam(r, "id"), "id")
	if !ok {
		return
	}

	err := h.store.DeleteTask(r.Context(), user.ID, taskID)
	if err != nil {
		handleStoreError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		response.Error(w, http.StatusNotFound, "not found")
	case errors.Is(err, store.ErrForbidden):
		response.Error(w, http.StatusForbidden, "forbidden")
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

func parseUUIDParam(w http.ResponseWriter, rawValue string, field string) (uuid.UUID, bool) {
	id, err := uuid.Parse(rawValue)
	if err != nil {
		response.Validation(w, map[string]string{field: "must be a valid uuid"})
		return uuid.Nil, false
	}

	return id, true
}

func sanitizeNullableString(input *string) *string {
	if input == nil {
		return nil
	}

	v := strings.TrimSpace(*input)
	if v == "" {
		return nil
	}

	return &v
}

func isValidStatus(v string) bool {
	return v == "todo" || v == "in_progress" || v == "done"
}

func isValidPriority(v string) bool {
	return v == "low" || v == "medium" || v == "high"
}
