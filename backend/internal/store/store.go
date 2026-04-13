package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("conflict")
)

type Store struct {
	db *pgxpool.Pool
}

type User struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	OwnerID     uuid.UUID `json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Task struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	ProjectID   uuid.UUID  `json:"project_id"`
	AssigneeID  *uuid.UUID `json:"assignee_id,omitempty"`
	CreatorID   uuid.UUID  `json:"creator_id"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateTaskParams struct {
	Title       string
	Description *string
	Status      string
	Priority    string
	AssigneeID  *uuid.UUID
	DueDate     *time.Time
}

type UpdateTaskParams struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *string
	AssigneeID  *uuid.UUID
	DueDate     *time.Time
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, name string, email string, passwordHash string) (User, error) {
	const query = `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at
	`

	var u User
	err := s.db.QueryRow(ctx, query, name, strings.ToLower(email), passwordHash).
		Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, ErrConflict
		}

		return User{}, fmt.Errorf("create user: %w", err)
	}

	return u, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (User, error) {
	const query = `
		SELECT id, name, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`

	var u User
	err := s.db.QueryRow(ctx, query, strings.ToLower(email)).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}

		return User{}, fmt.Errorf("get user by email: %w", err)
	}

	return u, nil
}

func (s *Store) ListProjectsForUser(ctx context.Context, userID uuid.UUID) ([]Project, error) {
	const query = `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.owner_id = $1 OR t.assignee_id = $1 OR t.creator_id = $1
		ORDER BY p.created_at DESC
	`

	rows, err := s.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	projects := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows projects: %w", err)
	}

	return projects, nil
}

func (s *Store) CreateProject(ctx context.Context, userID uuid.UUID, name string, description *string) (Project, error) {
	const query = `
		INSERT INTO projects (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, owner_id, created_at
	`

	var p Project
	err := s.db.QueryRow(ctx, query, name, description, userID).
		Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		return Project{}, fmt.Errorf("create project: %w", err)
	}

	return p, nil
}

func (s *Store) GetProjectWithTasks(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (Project, []Task, error) {
	const projectQuery = `
		SELECT id, name, description, owner_id, created_at
		FROM projects
		WHERE id = $1
	`

	var p Project
	err := s.db.QueryRow(ctx, projectQuery, projectID).
		Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Project{}, nil, ErrNotFound
		}

		return Project{}, nil, fmt.Errorf("get project: %w", err)
	}

	allowed, err := s.userCanAccessProject(ctx, userID, projectID)
	if err != nil {
		return Project{}, nil, err
	}
	if !allowed {
		return Project{}, nil, ErrForbidden
	}

	tasks, err := s.listTasksByProject(ctx, projectID, nil, nil)
	if err != nil {
		return Project{}, nil, err
	}

	return p, tasks, nil
}

func (s *Store) UpdateProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, name *string, description *string) (Project, error) {
	ownerID, err := s.getProjectOwner(ctx, projectID)
	if err != nil {
		return Project{}, err
	}
	if ownerID != userID {
		return Project{}, ErrForbidden
	}

	const query = `
		UPDATE projects
		SET name = COALESCE($1, name),
			description = COALESCE($2, description)
		WHERE id = $3
		RETURNING id, name, description, owner_id, created_at
	`

	var p Project
	err = s.db.QueryRow(ctx, query, name, description, projectID).
		Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Project{}, ErrNotFound
		}

		return Project{}, fmt.Errorf("update project: %w", err)
	}

	return p, nil
}

func (s *Store) DeleteProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) error {
	ownerID, err := s.getProjectOwner(ctx, projectID)
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}

	cmdTag, err := s.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) ListProjectTasks(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, status *string, assigneeID *uuid.UUID) ([]Task, error) {
	projectExists, err := s.projectExists(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !projectExists {
		return nil, ErrNotFound
	}

	allowed, err := s.userCanAccessProject(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrForbidden
	}

	return s.listTasksByProject(ctx, projectID, status, assigneeID)
}

func (s *Store) CreateTask(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, params CreateTaskParams) (Task, error) {
	projectExists, err := s.projectExists(ctx, projectID)
	if err != nil {
		return Task{}, err
	}
	if !projectExists {
		return Task{}, ErrNotFound
	}

	allowed, err := s.userCanAccessProject(ctx, userID, projectID)
	if err != nil {
		return Task{}, err
	}
	if !allowed {
		return Task{}, ErrForbidden
	}

	const query = `
		INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
	`

	var t Task
	err = s.db.QueryRow(ctx, query, params.Title, params.Description, params.Status, params.Priority, projectID, params.AssigneeID, userID, params.DueDate).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}

	return t, nil
}

func (s *Store) UpdateTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID, params UpdateTaskParams) (Task, error) {
	allowed, err := s.userCanModifyTask(ctx, userID, taskID)
	if err != nil {
		return Task{}, err
	}
	if !allowed {
		return Task{}, ErrForbidden
	}

	const query = `
		UPDATE tasks
		SET title = COALESCE($1, title),
			description = COALESCE($2, description),
			status = COALESCE($3, status),
			priority = COALESCE($4, priority),
			assignee_id = COALESCE($5, assignee_id),
			due_date = COALESCE($6, due_date),
			updated_at = NOW()
		WHERE id = $7
		RETURNING id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
	`

	var t Task
	err = s.db.QueryRow(ctx, query, params.Title, params.Description, params.Status, params.Priority, params.AssigneeID, params.DueDate, taskID).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Task{}, ErrNotFound
		}

		return Task{}, fmt.Errorf("update task: %w", err)
	}

	return t, nil
}

func (s *Store) DeleteTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) error {
	allowed, err := s.userCanDeleteTask(ctx, userID, taskID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}

	cmdTag, err := s.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, taskID)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) listTasksByProject(ctx context.Context, projectID uuid.UUID, status *string, assigneeID *uuid.UUID) ([]Task, error) {
	query := `
		SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		FROM tasks
		WHERE project_id = $1
	`

	args := []any{projectID}
	argPos := 2

	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, *status)
		argPos++
	}

	if assigneeID != nil {
		query += fmt.Sprintf(" AND assignee_id = $%d", argPos)
		args = append(args, *assigneeID)
	}

	query += " ORDER BY created_at DESC"

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows task: %w", err)
	}

	return tasks, nil
}

func (s *Store) projectExists(ctx context.Context, projectID uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1)`, projectID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check project exists: %w", err)
	}

	return exists, nil
}

func (s *Store) userCanAccessProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM projects p
			LEFT JOIN tasks t ON t.project_id = p.id
			WHERE p.id = $1
			  AND (
				p.owner_id = $2
				OR t.assignee_id = $2
				OR t.creator_id = $2
			  )
		)
	`

	var allowed bool
	err := s.db.QueryRow(ctx, query, projectID, userID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check project access: %w", err)
	}

	return allowed, nil
}

func (s *Store) getProjectOwner(ctx context.Context, projectID uuid.UUID) (uuid.UUID, error) {
	var ownerID uuid.UUID
	err := s.db.QueryRow(ctx, `SELECT owner_id FROM projects WHERE id = $1`, projectID).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrNotFound
		}

		return uuid.Nil, fmt.Errorf("get project owner: %w", err)
	}

	return ownerID, nil
}

func (s *Store) userCanModifyTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) (bool, error) {
	const query = `
		SELECT p.owner_id, t.creator_id, t.assignee_id
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		WHERE t.id = $1
	`

	var ownerID uuid.UUID
	var creatorID uuid.UUID
	var assigneeID *uuid.UUID
	err := s.db.QueryRow(ctx, query, taskID).Scan(&ownerID, &creatorID, &assigneeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrNotFound
		}

		return false, fmt.Errorf("check task mod access: %w", err)
	}

	if ownerID == userID || creatorID == userID {
		return true, nil
	}

	if assigneeID != nil && *assigneeID == userID {
		return true, nil
	}

	return false, nil
}

func (s *Store) userCanDeleteTask(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) (bool, error) {
	const query = `
		SELECT p.owner_id, t.creator_id
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		WHERE t.id = $1
	`

	var ownerID uuid.UUID
	var creatorID uuid.UUID
	err := s.db.QueryRow(ctx, query, taskID).Scan(&ownerID, &creatorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrNotFound
		}

		return false, fmt.Errorf("check task delete access: %w", err)
	}

	return ownerID == userID || creatorID == userID, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == "23505"
}
