package server

import (
	"context"
	"fmt"
	"log"

	pb "observability_project/proto/user"
	"observability_project/user-service/repository"
)

// UserServer implements the gRPC UserServiceServer interface
type UserServer struct {
	pb.UnimplementedUserServiceServer // Embedded for forward compatibility
	repo                              *repository.UserRepository
}

// NewUserServer creates a new UserServer
func NewUserServer(repo *repository.UserRepository) *UserServer {
	return &UserServer{
		repo: repo,
	}
}

// CreateUser implements the CreateUser RPC method
func (s *UserServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.Printf("CreateUser called with email=%s, name=%s", req.Email, req.Name)

	// Validate request
	if req.Email == "" || req.Name == "" {
		return &pb.CreateUserResponse{
			Error: "email and name are required",
		}, nil
	}

	// Create a user in a database
	user, err := s.repo.CreateUser(ctx, req.Email, req.Name)
	if err != nil {
		log.Printf("Failed to create user: %v", err)
		return &pb.CreateUserResponse{
			Error: fmt.Sprintf("database error: %v", err),
		}, nil
	}

	// Convert repository User to protobuf User
	pbUser := &pb.User{
		Id:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Unix(),
	}

	return &pb.CreateUserResponse{
		User: pbUser,
	}, nil
}

// GetUser implements the GetUser RPC method
func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("GetUser called with userId=%d", req.UserId)

	if req.UserId <= 0 {
		return &pb.GetUserResponse{
			Error: "invalid user_id",
		}, nil
	}

	user, err := s.repo.GetUserByID(ctx, req.UserId)
	if err != nil {
		log.Printf("Failed to get user: %v", err)
		return &pb.GetUserResponse{
			Error: fmt.Sprintf("user not found: %v", err),
		}, nil
	}

	pbUser := &pb.User{
		Id:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Unix(),
	}

	return &pb.GetUserResponse{
		User: pbUser,
	}, nil
}

// ListUsers implements the ListUsers RPC method
func (s *UserServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	log.Printf("ListUsers called")

	users, err := s.repo.ListAllUsers(ctx)
	if err != nil {
		log.Printf("Failed to list users: %v", err)
		return &pb.ListUsersResponse{
			Error: fmt.Sprintf("database error: %v", err),
		}, nil
	}

	// Convert repository users to protobuf users
	var pbUsers []*pb.User
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			Id:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			CreatedAt: user.CreatedAt.Unix(),
		})
	}

	return &pb.ListUsersResponse{
		Users: pbUsers,
	}, nil
}
