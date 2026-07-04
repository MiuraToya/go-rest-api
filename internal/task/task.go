package task

import (
	"strings"
	"time"
)

type Status string

const (
	StatusTodo Status = "todo"
	StatusDone Status = "done"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateInput struct {
	Title       string
	Description string
}

func NewTask(input CreateInput, createdAt time.Time) Task {
	return Task{
		ID:          0,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Status:      StatusTodo,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}
}
