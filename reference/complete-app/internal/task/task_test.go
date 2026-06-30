package task

import (
	"errors"
	"testing"
	"time"
)

func TestNewTask_CreateInput_ReturnsNormalizedTodoTask(t *testing.T) {
	fixedNow := time.Date(2026, 6, 7, 1, 2, 3, 0, time.FixedZone("JST", 9*60*60))

	task := newTask(CreateInput{
		Title:       "  Write Go tutorial  ",
		Description: "  Cover structs and interfaces  ",
	}, fixedNow)

	expectedTime := fixedNow.UTC()
	if task.ID != 0 {
		t.Fatalf("expected zero ID before persistence, got %d", task.ID)
	}
	if task.Title != "Write Go tutorial" {
		t.Fatalf("expected trimmed title, got %q", task.Title)
	}
	if task.Description != "Cover structs and interfaces" {
		t.Fatalf("expected trimmed description, got %q", task.Description)
	}
	if task.Status != StatusTodo {
		t.Fatalf("expected default status %q, got %q", StatusTodo, task.Status)
	}
	if !task.CreatedAt.Equal(expectedTime) {
		t.Fatalf("expected CreatedAt %v, got %v", expectedTime, task.CreatedAt)
	}
	if !task.UpdatedAt.Equal(expectedTime) {
		t.Fatalf("expected UpdatedAt %v, got %v", expectedTime, task.UpdatedAt)
	}
}

func TestTaskValidate_EmptyTitle_ReturnsInvalidTask(t *testing.T) {
	task := Task{
		Title:       "  ",
		Description: "Cover structs and interfaces",
		Status:      StatusTodo,
	}

	err := task.Validate()

	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

func TestStatusValidate_UnknownStatus_ReturnsInvalidTask(t *testing.T) {
	status := Status("blocked")

	err := status.Validate()

	if !errors.Is(err, ErrInvalidTask) {
		t.Fatalf("expected ErrInvalidTask, got %v", err)
	}
}

func TestFilterNormalize_EmptyLimit_UsesDefaultLimit(t *testing.T) {
	filter := Filter{}

	normalized := filter.Normalize()

	if normalized.Limit != 20 {
		t.Fatalf("expected default limit 20, got %d", normalized.Limit)
	}
}
