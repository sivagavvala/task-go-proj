package resolvers

import "task-go-proj/gateway/client"

// ---------------------------------------------------------
// Resolver is the ROOT struct that all resolvers hang off.
//
// gqlgen generates methods on this struct for every
// Query and Mutation in the schema.
//
// We put the gRPC client here so every resolver can use it.
// This is dependency injection again: main.go creates the
// client and passes it in.
// ---------------------------------------------------------

type Resolver struct {
	TaskClient *client.TaskClient
	UserClient *client.UserClient
}
