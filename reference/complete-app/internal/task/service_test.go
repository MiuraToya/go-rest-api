package task

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUpdateTask_InvalidStatus_ReturnsValidationError(t *testing.T) {
	// 不正な status を更新しようとしたとき、保存前にバリデーションエラーになることを確認する。
	// 入力検証を service 層に寄せることで、handler と repository の責務を薄く保てる。
	// Arrange
	repository := &stubRepository{
		getByIDFn: func(_ context.Context, id int64) (Task, error) {
			return Task{
				ID:          id,
				Title:       "Review code",
				Description: "Check the API tutorial",
				Status:      StatusTodo,
				CreatedAt:   time.Date(2026, 6, 7, 1, 2, 3, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 6, 7, 1, 2, 3, 0, time.UTC),
			}, nil
		},
		updateFn: func(_ context.Context, value Task) (Task, error) {
			t.Fatalf("repository.Update should not be called for invalid input, got %+v", value)
			return Task{}, nil
		},
	}
	service := newService(repository, time.Now)
	invalidStatus := Status("blocked")

	// Act
	_, err := service.Update(context.Background(), 1, UpdateInput{Status: &invalidStatus})

	// Assert
	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

type stubRepository struct {
	listFn    func(ctx context.Context, filter Filter) ([]Task, error)
	getByIDFn func(ctx context.Context, id int64) (Task, error)
	createFn  func(ctx context.Context, value Task) (Task, error)
	updateFn  func(ctx context.Context, value Task) (Task, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (s *stubRepository) List(ctx context.Context, filter Filter) ([]Task, error) {
	if s.listFn == nil {
		return nil, nil
	}
	return s.listFn(ctx, filter)
}

func (s *stubRepository) GetByID(ctx context.Context, id int64) (Task, error) {
	if s.getByIDFn == nil {
		return Task{}, nil
	}
	return s.getByIDFn(ctx, id)
}

func (s *stubRepository) Create(ctx context.Context, value Task) (Task, error) {
	if s.createFn == nil {
		return value, nil
	}
	return s.createFn(ctx, value)
}

func (s *stubRepository) Update(ctx context.Context, value Task) (Task, error) {
	if s.updateFn == nil {
		return value, nil
	}
	return s.updateFn(ctx, value)
}

func (s *stubRepository) Delete(ctx context.Context, id int64) error {
	if s.deleteFn == nil {
		return nil
	}
	return s.deleteFn(ctx, id)
}
