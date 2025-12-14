package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/micro-service-sandbox/services/task-service/internal/model"
	"github.com/micro-service-sandbox/services/task-service/internal/pubsub"
	"github.com/micro-service-sandbox/services/task-service/internal/repository"
	"github.com/micro-service-sandbox/services/task-service/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TaskHandler struct {
	pb.UnimplementedTaskServiceServer
	taskRepo  repository.TaskRepository
	userRepo  repository.UserRepository
	publisher pubsub.Publisher
}

func NewTaskHandler(taskRepo repository.TaskRepository, userRepo repository.UserRepository, publisher pubsub.Publisher) *TaskHandler {
	return &TaskHandler{
		taskRepo:  taskRepo,
		userRepo:  userRepo,
		publisher: publisher,
	}
}

func (h *TaskHandler) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.Task, error) {
	// Verify user exists
	user, err := h.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	// Verify user is active
	if !user.IsActive {
		return nil, status.Errorf(codes.PermissionDenied, "user is not active")
	}

	taskStatus := req.Status
	if taskStatus == "" {
		taskStatus = "pending"
	}

	task := &model.Task{
		ID:     uuid.New().String(),
		Name:   req.Name,
		UserID: req.UserId,
		Status: taskStatus,
	}

	if err := h.taskRepo.Create(ctx, task); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create task: %v", err)
	}

	// Publish task event
	if h.publisher != nil {
		event := pubsub.TaskEvent{
			EventType: pubsub.TaskEventTypeCreated,
			TaskID:    task.ID,
			TaskName:  task.Name,
		}
		if err := h.publisher.PublishTaskEvent(ctx, event); err != nil {
			// Log but don't fail the request
		}
	}

	return &pb.Task{
		Id:       task.ID,
		Name:     task.Name,
		UserId:   task.UserID,
		Status:   task.Status,
		UserName: user.Name,
	}, nil
}

func (h *TaskHandler) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.Task, error) {
	task, err := h.taskRepo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "task not found: %v", err)
	}

	userName := ""
	if user, err := h.userRepo.GetByID(ctx, task.UserID); err == nil {
		userName = user.Name
	}

	return &pb.Task{
		Id:       task.ID,
		Name:     task.Name,
		UserId:   task.UserID,
		Status:   task.Status,
		UserName: userName,
	}, nil
}

func (h *TaskHandler) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	tasks, err := h.taskRepo.List(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list tasks: %v", err)
	}

	pbTasks := make([]*pb.Task, len(tasks))
	for i, task := range tasks {
		userName := ""
		if user, err := h.userRepo.GetByID(ctx, task.UserID); err == nil {
			userName = user.Name
		}

		pbTasks[i] = &pb.Task{
			Id:       task.ID,
			Name:     task.Name,
			UserId:   task.UserID,
			Status:   task.Status,
			UserName: userName,
		}
	}

	return &pb.ListTasksResponse{Tasks: pbTasks}, nil
}

func (h *TaskHandler) UpdateTask(ctx context.Context, req *pb.UpdateTaskRequest) (*pb.Task, error) {
	task, err := h.taskRepo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "task not found: %v", err)
	}

	// Verify user exists if changing user
	if req.UserId != "" && req.UserId != task.UserID {
		if _, err := h.userRepo.GetByID(ctx, req.UserId); err != nil {
			return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
		}
		task.UserID = req.UserId
	}

	if req.Name != "" {
		task.Name = req.Name
	}
	if req.Status != "" {
		task.Status = req.Status
	}

	if err := h.taskRepo.Update(ctx, task); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update task: %v", err)
	}

	// Publish task event
	if h.publisher != nil {
		event := pubsub.TaskEvent{
			EventType: pubsub.TaskEventTypeUpdated,
			TaskID:    task.ID,
			TaskName:  task.Name,
		}
		if err := h.publisher.PublishTaskEvent(ctx, event); err != nil {
			// Log but don't fail the request
		}
	}

	userName := ""
	if user, err := h.userRepo.GetByID(ctx, task.UserID); err == nil {
		userName = user.Name
	}

	return &pb.Task{
		Id:       task.ID,
		Name:     task.Name,
		UserId:   task.UserID,
		Status:   task.Status,
		UserName: userName,
	}, nil
}

func (h *TaskHandler) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskResponse, error) {
	// Get task name before deleting
	task, _ := h.taskRepo.GetByID(ctx, req.Id)

	if err := h.taskRepo.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete task: %v", err)
	}

	// Publish task event
	if h.publisher != nil && task != nil {
		event := pubsub.TaskEvent{
			EventType: pubsub.TaskEventTypeDeleted,
			TaskID:    req.Id,
			TaskName:  task.Name,
		}
		if err := h.publisher.PublishTaskEvent(ctx, event); err != nil {
			// Log but don't fail the request
		}
	}

	return &pb.DeleteTaskResponse{}, nil
}
