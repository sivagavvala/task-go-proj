package repository

import (
	"context"
	"errors"

	"task-go-proj/internal/models"

	"gorm.io/gorm"
)

// ---------------------------------------------------------
// REPOSITORY — the ONLY layer that talks to the database.
//
// Why an interface?
//   1. The service layer depends on the INTERFACE, not the struct.
//      So you can swap the real DB for a fake one in tests.
//   2. It's a contract: "these are the ONLY ways to touch data."
//
// Every method takes a context.Context as the first argument.
// The context carries:
//   - A deadline (timeout) — if the DB is slow, give up
//   - A cancel signal — if the caller gave up, stop working
//   - Request values (user ID, trace IDs)
// ---------------------------------------------------------

type TaskRepository interface {
	Create(ctx context.Context, task *models.Task) (*models.Task, error)
	GetByID(ctx context.Context, id uint32) (*models.Task, error)
	Update(ctx context.Context, task *models.Task) (*models.Task, error)
	Delete(ctx context.Context, id uint32) error
	List(ctx context.Context, status string, createdBy, page, limit uint32) ([]models.Task, int64, error)
	// GetTaskStats(ctx context.Context) (map[string]int64, error) // New method for task statistics
	GetStats(ctx context.Context) (todo, inProgress, done int64, err error)
	BulkUpdateStatus(ctx context.Context, ids []uint32, status string) (int64, error) // New method for bulk update
}

// taskRepo is the IMPLEMENTATION of the interface.
// It holds a *gorm.DB — the database connection.
// It's unexported (lowercase t) — outsiders use it only through the interface.
type taskRepo struct {
	db *gorm.DB
}

// NewTaskRepository creates a new repository.
// It returns the INTERFACE type, not the struct.
// This is dependency injection: the caller passes the DB in.
func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepo{db: db}
}

func (r *taskRepo) Create(ctx context.Context, task *models.Task) (*models.Task, error) {
	// WithContext passes the context's deadline/cancel to the DB driver.
	// If the context times out, the DB query is cancelled too.
	if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, err
	}
	return task, nil
}

func (r *taskRepo) GetByID(ctx context.Context, id uint32) (*models.Task, error) {
	var task models.Task
	// First(&task, id) = SELECT * FROM tasks WHERE id = ? LIMIT 1
	if err := r.db.WithContext(ctx).First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // not found — we'll handle this in the service
		}
		return nil, err
	}
	return &task, nil
}

func (r *taskRepo) Update(ctx context.Context, task *models.Task) (*models.Task, error) {
	// Save updates ALL fields. For partial updates you'd use .Updates()
	if err := r.db.WithContext(ctx).Save(task).Error; err != nil {
		return nil, err
	}
	return task, nil
}

func (r *taskRepo) Delete(ctx context.Context, id uint32) error {
	// Delete(&models.Task{}, id) = DELETE FROM tasks WHERE id = ?
	result := r.db.WithContext(ctx).Delete(&models.Task{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *taskRepo) List(ctx context.Context, status string, createdBy, page, limit uint32) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Task{})

	// If a status filter was given, add a WHERE clause
	if status != "" {
		query = query.Where("status = ?", status)
	}
	// If created_by filter was given, add a WHERE clause
	if createdBy > 0 {
		query = query.Where("created_by = ?", createdBy)
	}

	// Count total matching rows (for pagination info)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Offset = how many rows to skip.  page=1, limit=10 → skip 0
	//                                   page=2, limit=10 → skip 10
	offset := (page - 1) * limit
	if err := query.Offset(int(offset)).Limit(int(limit)).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

func (r *taskRepo) GetStats(ctx context.Context) (todo, inProgress, done int64, err error) {
	// Count tasks with status "todo"
	if err := r.db.WithContext(ctx).Model(&models.Task{}).Where("status = ?", "todo").Count(&todo).Error; err != nil {
		return 0, 0, 0, err
	}

	// Count tasks with status "in_progress"
	if err := r.db.WithContext(ctx).Model(&models.Task{}).Where("status = ?", "in_progress").Count(&inProgress).Error; err != nil {
		return 0, 0, 0, err
	}

	// Count tasks with status "done"
	if err := r.db.WithContext(ctx).Model(&models.Task{}).Where("status = ?", "done").Count(&done).Error; err != nil {
		return 0, 0, 0, err
	}

	return todo, inProgress, done, nil
}

func (r *taskRepo) BulkUpdateStatus(ctx context.Context, ids []uint32, status string) (int64, error) {
	// Validate status
	if status != "todo" && status != "in_progress" && status != "done" {
		return 0, errors.New("invalid status: must be todo, in_progress, or done")
	}

	// Perform the bulk update
	result := r.db.WithContext(ctx).Model(&models.Task{}).Where("id IN ?", ids).Update("status", status)
	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
