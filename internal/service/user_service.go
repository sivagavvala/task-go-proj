package service

import (
	"context"
	"fmt"

	taskpb "task-go-proj/api/pb"
	"task-go-proj/internal/models"
	"task-go-proj/internal/repository"
)

type UserService interface {
	Create(ctx context.Context, user *models.User) (*models.User, error)
	GetByID(ctx context.Context, id uint32) (*models.User, error)
	GetDashboard(ctx context.Context, userID uint32) (*Dashboard, error)
}

// Dashboard is a plain Go struct — NOT a proto, NOT a GORM model.
// It's a service-layer type that combines data from multiple sources.
type Dashboard struct {
	User       *models.User
	Tasks      []*taskpb.Task
	Todo       uint32
	InProgress uint32
	Done       uint32
	TotalTasks uint32
}

type userService struct {
	repo       repository.UserRepository
	taskClient taskpb.TaskServiceClient // gRPC client to call Task Service
}

// NewUserService takes BOTH a repo AND a task gRPC client.
// This is inter-service dependency injection:
// the User Service depends on Task Service via its gRPC client interface.
func NewUserService(repo repository.UserRepository, taskClient taskpb.TaskServiceClient) UserService {
	return &userService{repo: repo, taskClient: taskClient}
}

func (s *userService) Create(ctx context.Context, user *models.User) (*models.User, error) {
	if user.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if user.Email == "" {
		return nil, fmt.Errorf("email is required")
	}
	return s.repo.Create(ctx, user)
}

func (s *userService) GetByID(ctx context.Context, id uint32) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

// GetDashboard — the star of the show.
// One API that:
//   1. Fetches user from OUR database
//   2. Calls Task Service (over gRPC) to get the user's tasks
//   3. Calls Task Service (over gRPC) to get task stats
// This is inter-service communication in action.
func (s *userService) GetDashboard(ctx context.Context, userID uint32) (*Dashboard, error) {
	// Step 1: Get the user from our DB
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Step 2: Call Task Service → ListTasks filtered by this user
	taskResp, err := s.taskClient.ListTasks(ctx, &taskpb.ListTasksRequest{
		Page:      1,
		Limit:     50,
		CreatedBy: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks: %w", err)
	}

	// Step 3: Call Task Service → GetTaskStats
	statsResp, err := s.taskClient.GetTaskStats(ctx, &taskpb.ListTasksRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch stats: %w", err)
	}

	return &Dashboard{
		User:       user,
		Tasks:      taskResp.Tasks,
		Todo:       statsResp.Todo,
		InProgress: statsResp.InProgress,
		Done:       statsResp.Done,
		TotalTasks: uint32(taskResp.Total),
	}, nil
}
