package service

import (
	"context"
	"fmt"

	"task-go-proj/internal/models"
	"task-go-proj/internal/repository"
)

// ---------------------------------------------------------
// SERVICE — business rules and validation.
//
// It sits between the handler (gRPC) and the repository (DB).
//
//   Handler: "someone wants to create a task with this data"
//   Service: "is the data valid? yes → tell the repo to save it"
//   Repo:    "saved, here's the result"
//
// The service does NOT know about:
//   - Protobuf messages (that's the handler's job)
//   - SQL or GORM (that's the repository's job)
// It only knows about models.Task and plain Go errors.
//
// Why not put this logic in the handler?
//   - The handler would get huge
//   - You can't reuse the rules from another caller (e.g. a cron job)
//   - Testing is harder when gRPC is mixed in
// ---------------------------------------------------------

type TaskService interface {
	Create(ctx context.Context, task *models.Task) (*models.Task, error)
	GetByID(ctx context.Context, id uint32) (*models.Task, error)
	Update(ctx context.Context, id uint32, title, description, status string) (*models.Task, error)
	Delete(ctx context.Context, id uint32) error
	List(ctx context.Context, status string, createdBy, page, limit uint32) ([]models.Task, int64, error)
	GetStats(ctx context.Context) (todo, inProgress, done int64, err error)
	BulkUpdateStatus(ctx context.Context, ids []uint32, status string) (int64, error)
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) Create(ctx context.Context, task *models.Task) (*models.Task, error) {
	// ---- Validation (business rules) ----
	if task.Title == "" {
		return nil, fmt.Errorf("title is required")
	}
	task.Status = "todo" // new tasks always start as "todo"
	return s.repo.Create(ctx, task)
}

func (s *taskService) GetByID(ctx context.Context, id uint32) (*models.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, fmt.Errorf("task not found")
	}
	return task, nil
}

func (s *taskService) Update(ctx context.Context, id uint32, title, description, status string) (*models.Task, error) {
	// First fetch the existing task
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, fmt.Errorf("task not found")
	}

	// Only update fields that were provided (non-empty)
	if title != "" {
		task.Title = title
	}
	if description != "" {
		task.Description = description
	}
	if status != "" {
		// Validate status
		if status != "todo" && status != "in_progress" && status != "done" {
			return nil, fmt.Errorf("invalid status: must be todo, in_progress, or done")
		}
		task.Status = status
	}

	return s.repo.Update(ctx, task)
}

func (s *taskService) Delete(ctx context.Context, id uint32) error {
	return s.repo.Delete(ctx, id)
}

func (s *taskService) List(ctx context.Context, status string, createdBy, page, limit uint32) ([]models.Task, int64, error) {
	// Default pagination
	if page == 0 {
		page = 1
	}
	if limit == 0 {
		limit = 10
	}
	return s.repo.List(ctx, status, createdBy, page, limit)
}

func (s *taskService) GetStats(ctx context.Context) (todo, inProgress, done int64, err error) {
	return s.repo.GetStats(ctx)
}

func (s *taskService) BulkUpdateStatus(ctx context.Context, ids []uint32, status string) (int64, error) {
	// Validate status
	if status != "todo" && status != "in_progress" && status != "done" {
		return 0, fmt.Errorf("invalid status: must be todo, in_progress, or done")
	}

	// raise if no IDs are provided
	if len(ids) == 0 {
		return 0, fmt.Errorf("no IDs provided for bulk update")
	}

	// Call the repository to perform the bulk update
	updatedCount, err := s.repo.BulkUpdateStatus(ctx, ids, status)
	if err != nil {
		return 0, fmt.Errorf("failed to bulk update status: %w", err)
	}

	return updatedCount, nil
}
