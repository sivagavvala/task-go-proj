package handlers

import (
	"context"
	"log"

	userpb "task-go-proj/api/pb/userpb"
	"task-go-proj/internal/models"
	"task-go-proj/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	userpb.UnimplementedUserServiceServer
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error) {
	log.Printf("CreateUser called: name=%s email=%s", req.GetName(), req.GetEmail())

	user := &models.User{
		Name:  req.GetName(),
		Email: req.GetEmail(),
	}

	created, err := h.svc.Create(ctx, user)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	return &userpb.UserResponse{
		Message: "user created",
		Code:    codes.OK.String(),
		User:    userModelToProto(created),
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	log.Printf("GetUser called: id=%d", req.GetId())

	user, err := h.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}

	return &userpb.UserResponse{
		Message: "user found",
		Code:    codes.OK.String(),
		User:    userModelToProto(user),
	}, nil
}

func (h *UserHandler) GetUserDashboard(ctx context.Context, req *userpb.GetUserDashboardRequest) (*userpb.DashboardResponse, error) {
	log.Printf("GetUserDashboard called: user_id=%d", req.GetUserId())

	dashboard, err := h.svc.GetDashboard(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	// Convert task proto (from Task Service) → user proto TaskSummary
	var tasks []*userpb.TaskSummary
	for _, t := range dashboard.Tasks {
		tasks = append(tasks, &userpb.TaskSummary{
			Id:     t.Id,
			Title:  t.Title,
			Status: t.Status,
		})
	}

	return &userpb.DashboardResponse{
		Message:    "dashboard loaded",
		User:       userModelToProto(dashboard.User),
		Tasks:      tasks,
		Todo:       dashboard.Todo,
		InProgress: dashboard.InProgress,
		Done:       dashboard.Done,
		TotalTasks: dashboard.TotalTasks,
	}, nil
}

func userModelToProto(u *models.User) *userpb.User {
	return &userpb.User{
		Id:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
}
