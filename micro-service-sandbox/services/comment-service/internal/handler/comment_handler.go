package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/micro-service-sandbox/services/comment-service/internal/model"
	"github.com/micro-service-sandbox/services/comment-service/internal/repository"
	"github.com/micro-service-sandbox/services/comment-service/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CommentHandler struct {
	pb.UnimplementedCommentServiceServer
	commentRepo repository.CommentRepository
	userRepo    repository.UserRepository
	taskRepo    repository.TaskRepository
}

func NewCommentHandler(commentRepo repository.CommentRepository, userRepo repository.UserRepository, taskRepo repository.TaskRepository) *CommentHandler {
	return &CommentHandler{
		commentRepo: commentRepo,
		userRepo:    userRepo,
		taskRepo:    taskRepo,
	}
}

func (h *CommentHandler) CreateComment(ctx context.Context, req *pb.CreateCommentRequest) (*pb.Comment, error) {
	// Validate user exists and is active
	user, err := h.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}
	if !user.IsActive {
		return nil, status.Error(codes.PermissionDenied, "user is not active")
	}

	comment := &model.Comment{
		ID:      uuid.New().String(),
		UserID:  req.UserId,
		TaskID:  req.TaskId,
		Content: req.Content,
	}

	if err := h.commentRepo.Create(ctx, comment); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create comment: %v", err)
	}

	return h.toProtoComment(ctx, comment), nil
}

func (h *CommentHandler) GetComment(ctx context.Context, req *pb.GetCommentRequest) (*pb.Comment, error) {
	comment, err := h.commentRepo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "comment not found: %v", err)
	}

	return h.toProtoComment(ctx, comment), nil
}

func (h *CommentHandler) ListComments(ctx context.Context, req *pb.ListCommentsRequest) (*pb.ListCommentsResponse, error) {
	comments, err := h.commentRepo.List(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list comments: %v", err)
	}

	pbComments := make([]*pb.Comment, len(comments))
	for i, comment := range comments {
		pbComments[i] = h.toProtoComment(ctx, comment)
	}

	return &pb.ListCommentsResponse{Comments: pbComments}, nil
}

func (h *CommentHandler) ListCommentsByTask(ctx context.Context, req *pb.ListCommentsByTaskRequest) (*pb.ListCommentsResponse, error) {
	comments, err := h.commentRepo.ListByTaskID(ctx, req.TaskId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list comments: %v", err)
	}

	pbComments := make([]*pb.Comment, len(comments))
	for i, comment := range comments {
		pbComments[i] = h.toProtoComment(ctx, comment)
	}

	return &pb.ListCommentsResponse{Comments: pbComments}, nil
}

func (h *CommentHandler) UpdateComment(ctx context.Context, req *pb.UpdateCommentRequest) (*pb.Comment, error) {
	comment, err := h.commentRepo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "comment not found: %v", err)
	}

	comment.Content = req.Content

	if err := h.commentRepo.Update(ctx, comment); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update comment: %v", err)
	}

	return h.toProtoComment(ctx, comment), nil
}

func (h *CommentHandler) DeleteComment(ctx context.Context, req *pb.DeleteCommentRequest) (*pb.DeleteCommentResponse, error) {
	if err := h.commentRepo.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete comment: %v", err)
	}

	return &pb.DeleteCommentResponse{}, nil
}

func (h *CommentHandler) toProtoComment(ctx context.Context, comment *model.Comment) *pb.Comment {
	pbComment := &pb.Comment{
		Id:      comment.ID,
		UserId:  comment.UserID,
		TaskId:  comment.TaskID,
		Content: comment.Content,
	}

	// Get user name
	if user, err := h.userRepo.GetByID(ctx, comment.UserID); err == nil {
		pbComment.UserName = user.Name
	}

	// Get task name
	if task, err := h.taskRepo.GetByID(ctx, comment.TaskID); err == nil {
		pbComment.TaskName = task.Name
	}

	return pbComment
}
