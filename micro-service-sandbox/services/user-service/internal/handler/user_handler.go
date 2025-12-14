package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/micro-service-sandbox/services/user-service/internal/model"
	"github.com/micro-service-sandbox/services/user-service/internal/pubsub"
	"github.com/micro-service-sandbox/services/user-service/internal/repository"
	"github.com/micro-service-sandbox/services/user-service/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	repo      repository.UserRepository
	publisher pubsub.Publisher
}

func NewUserHandler(repo repository.UserRepository, pub pubsub.Publisher) *UserHandler {
	return &UserHandler{
		repo:      repo,
		publisher: pub,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	user := &model.User{
		ID:       uuid.New().String(),
		Name:     req.Name,
		Email:    req.Email,
		IsActive: true,
	}

	if err := h.repo.Create(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create user: %v", err)
	}

	// Publish event
	event := pubsub.UserEvent{
		EventType: pubsub.EventTypeUserCreated,
		UserID:    user.ID,
		UserName:  user.Name,
		IsActive:  user.IsActive,
	}
	if err := h.publisher.PublishUserEvent(ctx, event); err != nil {
		// Log but don't fail the request
	}

	return &pb.User{
		Id:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		IsActive: user.IsActive,
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	user, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	return &pb.User{
		Id:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		IsActive: user.IsActive,
	}, nil
}

func (h *UserHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	users, err := h.repo.List(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list users: %v", err)
	}

	pbUsers := make([]*pb.User, len(users))
	for i, user := range users {
		pbUsers[i] = &pb.User{
			Id:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			IsActive: user.IsActive,
		}
	}

	return &pb.ListUsersResponse{Users: pbUsers}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	user, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	user.Name = req.Name
	user.Email = req.Email
	user.IsActive = req.IsActive

	if err := h.repo.Update(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update user: %v", err)
	}

	// Publish event
	event := pubsub.UserEvent{
		EventType: pubsub.EventTypeUserUpdated,
		UserID:    user.ID,
		UserName:  user.Name,
		IsActive:  user.IsActive,
	}
	if err := h.publisher.PublishUserEvent(ctx, event); err != nil {
		// Log but don't fail the request
	}

	return &pb.User{
		Id:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		IsActive: user.IsActive,
	}, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if err := h.repo.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete user: %v", err)
	}

	// Publish event
	event := pubsub.UserEvent{
		EventType: pubsub.EventTypeUserDeleted,
		UserID:    req.Id,
		UserName:  "",
	}
	if err := h.publisher.PublishUserEvent(ctx, event); err != nil {
		// Log but don't fail the request
	}

	return &pb.DeleteUserResponse{}, nil
}
