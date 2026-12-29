package resolvers

// ---------------------------------------------------------
// Helper functions live HERE, not in task.resolvers.go.
//
// WHY: gqlgen OWNS the *.resolvers.go files. When you
// re-run "gqlgen generate", it rewrites them and moves
// any "unknown" code (like helpers) into a comment block.
//
// Anything that isn't a resolver method goes in a separate
// file so gqlgen leaves it alone.
// ---------------------------------------------------------

import (
	pb "task-go-proj/api/pb"
	"task-go-proj/gateway/graph/generated"
)

func protoTaskToGQL(t *pb.Task) *generated.Task {
	id := int(t.Id)
	createdBy := int(t.CreatedBy)
	return &generated.Task{
		ID:          id,
		Title:       t.Title,
		Description: &t.Description,
		Status:      t.Status,
		CreatedBy:   createdBy,
	}
}

func protoToGraphQL(resp *pb.TaskResponse) *generated.TaskResponse {
	var task *generated.Task
	if resp.Task != nil {
		task = protoTaskToGQL(resp.Task)
	}
	return &generated.TaskResponse{
		Message: resp.Message,
		Code:    resp.Code,
		Task:    task,
	}
}
