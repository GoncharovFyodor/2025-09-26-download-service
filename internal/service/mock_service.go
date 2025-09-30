package service

import (
	"context"

	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/models"
)

// MockTaskService - мок для TaskService интерфейса
// Используется в тестах для изоляции от реальной имплементации
type MockTaskService struct {
	StartFunc     func(ctx context.Context) error
	CloseFn       func(ctx context.Context) error
	CreateTaskFn  func(ctx context.Context, urls []string) (*models.Task, error)
	GetTasksFn    func(ctx context.Context) ([]*models.Task, error)
	GetTaskByIDFn func(ctx context.Context, id string) (*models.Task, error)
}

func (m *MockTaskService) Start(ctx context.Context) error {
	if m.StartFunc != nil {
		return m.StartFunc(ctx)
	}
	return nil
}

func (m *MockTaskService) Close(ctx context.Context) error {
	if m.CloseFn != nil {
		return m.CloseFn(ctx)
	}
	return nil
}

func (m *MockTaskService) CreateTask(ctx context.Context, urls []string) (*models.Task, error) {
	if m.CreateTaskFn != nil {
		return m.CreateTaskFn(ctx, urls)
	}
	return nil, nil
}

func (m *MockTaskService) GetTasks(ctx context.Context) ([]*models.Task, error) {
	if m.GetTasksFn != nil {
		return m.GetTasksFn(ctx)
	}
	return nil, nil
}

func (m *MockTaskService) GetTaskByID(ctx context.Context, id string) (*models.Task, error) {
	if m.GetTaskByIDFn != nil {
		return m.GetTaskByIDFn(ctx, id)
	}
	return nil, nil
}
