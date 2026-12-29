package handlers

import (
	"context"
	"log"

	pb "task-go-proj/api/pb"
	"task-go-proj/internal/models"
	"task-go-proj/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ---------------------------------------------------------
// HANDLER — the gRPC entry point.
//
// This is the layer that:
//   1. Receives a protobuf REQUEST message from the network
//   2. Converts it to a models.Task (proto → model)
//   3. Calls the service layer
//   4. Converts the result back to a protobuf RESPONSE (model → proto)
//   5. Returns proper gRPC status codes on error
//
// It implements the TaskServiceServer interface that protoc
// generated in task_grpc.pb.go.
//
// pb.UnimplementedTaskServiceServer is EMBEDDED so that
// any RPC you forget to implement returns "unimplemented"
// instead of a compile error. This is required by gRPC-Go.
// ---------------------------------------------------------

type TaskHandler struct {
	pb.UnimplementedTaskServiceServer // safety net
	svc                               service.TaskService
}

// NewTaskHandler creates a handler. The service is injected.
func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// ---------------------------------------------------------
// CreateTask — the full journey of one RPC call:
//
// 1. gRPC deserializes the bytes into *pb.CreateTaskRequest
// 2. We read the fields and build a models.Task
// 3. Service validates and saves
// 4. We build *pb.TaskResponse from the saved model
// 5. gRPC serializes it back to bytes and sends it
// ---------------------------------------------------------

func (h *TaskHandler) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.TaskResponse, error) {
	log.Printf("CreateTask called: title=%s", req.GetTitle())

	// Proto → Model
	task := &models.Task{
		Title:       req.GetTitle(),
		Description: req.GetDescription(),
		CreatedBy:   req.GetCreatedBy(),
	}

	// Call service
	created, err := h.svc.Create(ctx, task)
	if err != nil {
		// Return a gRPC error with the right code.
		// status.Errorf creates an error that gRPC understands.
		// codes.InvalidArgument = the client sent bad data.
		// codes.Internal = something broke on our side.
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	// Model → Proto (the response)
	return &pb.TaskResponse{
		Message: "task created",
		Code:    codes.OK.String(),
		Task:    modelToProto(created),
	}, nil
}

func (h *TaskHandler) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.TaskResponse, error) {
	log.Printf("GetTask called: id=%d", req.GetId())

	task, err := h.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}

	return &pb.TaskResponse{
		Message: "task found",
		Code:    codes.OK.String(),
		Task:    modelToProto(task),
	}, nil
}

func (h *TaskHandler) UpdateTask(ctx context.Context, req *pb.UpdateTaskRequest) (*pb.TaskResponse, error) {
	log.Printf("UpdateTask called: id=%d", req.GetId())

	task, err := h.svc.Update(ctx, req.GetId(), req.GetTitle(), req.GetDescription(), req.GetStatus())
	if err != nil {
		if err.Error() == "task not found" {
			return nil, status.Errorf(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	return &pb.TaskResponse{
		Message: "task updated",
		Code:    codes.OK.String(),
		Task:    modelToProto(task),
	}, nil
}

func (h *TaskHandler) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteResponse, error) {
	log.Printf("DeleteTask called: id=%d", req.GetId())

	err := h.svc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "task not found")
	}

	return &pb.DeleteResponse{
		Message: "task deleted",
		Code:    codes.OK.String(),
	}, nil
}

func (h *TaskHandler) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.TaskListResponse, error) {
	log.Printf("ListTasks called: page=%d limit=%d status=%s", req.GetPage(), req.GetLimit(), req.GetStatus())

	tasks, total, err := h.svc.List(ctx, req.GetStatus(), req.GetCreatedBy(), req.GetPage(), req.GetLimit())
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	// Convert each model to proto
	var pbTasks []*pb.Task
	for _, t := range tasks {
		pbTasks = append(pbTasks, modelToProto(&t))
	}

	return &pb.TaskListResponse{
		Message: "tasks retrieved",
		Code:    codes.OK.String(),
		Tasks:   pbTasks,
		Total:   uint32(total),
	}, nil
}

func (h *TaskHandler) GetTaskStats(ctx context.Context, req *pb.ListTasksRequest) (*pb.TaskStatsResponse, error) {
	log.Printf("GetTaskStats called")

	todo, inProgress, done, err := h.svc.GetStats(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &pb.TaskStatsResponse{
		Message:    "task stats retrieved",
		Todo:       uint32(todo),
		InProgress: uint32(inProgress),
		Done:       uint32(done),
	}, nil
}

func (h *TaskHandler) BulkUpdateStatus(ctx context.Context, req *pb.BulkUpdateStatusRequest) (*pb.BulkUpdateStatusResponse, error) {
	log.Printf("BulkUpdateStatus called: ids=%v status=%s", req.GetIds(), req.GetStatus())

	updatedCount, err := h.svc.BulkUpdateStatus(ctx, req.GetIds(), req.GetStatus())
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &pb.BulkUpdateStatusResponse{
		Message:      "bulk update completed",
		UpdatedCount: uint32(updatedCount),
	}, nil
}

// ---------------------------------------------------------
// modelToProto — converts a DB model to a proto message.
// This is the "translation" between the two worlds.
// ---------------------------------------------------------
func modelToProto(t *models.Task) *pb.Task {
	return &pb.Task{
		Id:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		CreatedBy:   t.CreatedBy,
	}
}
