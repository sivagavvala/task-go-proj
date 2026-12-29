package client

import (
	"context"
	"log"

	userpb "task-go-proj/api/pb/userpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserClient struct {
	conn   *grpc.ClientConn
	Client userpb.UserServiceClient
}

func NewUserClient(address string) (*UserClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := userpb.NewUserServiceClient(conn)
	log.Printf("Connected to user service at %s", address)
	return &UserClient{conn: conn, Client: client}, nil
}

func (c *UserClient) Close() {
	c.conn.Close()
}

func (c *UserClient) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error) {
	return c.Client.CreateUser(ctx, req)
}

func (c *UserClient) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	return c.Client.GetUser(ctx, req)
}

func (c *UserClient) GetUserDashboard(ctx context.Context, req *userpb.GetUserDashboardRequest) (*userpb.DashboardResponse, error) {
	return c.Client.GetUserDashboard(ctx, req)
}
