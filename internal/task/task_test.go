package task

import (
	"testing"
	"time"
)

func TestNewTask_CreateInput_ReturnsNormalizedTodoTask(t *testing.T) {
	// Arrange
	input := CreateInput{
		Title:       "  Write Go tutorial  ",
		Description: "  Cover structs and interfaces  ",
	}
	var JST = time.FixedZone("JST", 9*60*60)
	fixedZone := time.Date(2026, 7, 3, 14, 30, 5, 0, JST)

	wantTitle := "Write Go tutorial"
	wantDescription := "Cover structs and interfaces"
	wantStatus := StatusTodo
	wantID := 0
	wantCreatedAt := time.Date(2026, 7, 3, 14, 30, 5, 0, JST)

	// Act
	task := NewTask(input, fixedZone)

	// Assert
	if task.Title != wantTitle {
		t.Fatalf("タイトルがトリムされていません: want=%q, got=%q", wantTitle, task.Title)
	}
	if task.Description != wantDescription {
		t.Fatalf("説明が正しくありません: want=%q, got=%q", wantDescription, task.Description)
	}
	if task.ID != wantID {
		t.Fatalf("IDが0になっていません: want=%q, got=%d", wantID, task.ID)
	}
	if task.Status != wantStatus {
		t.Fatalf("ステータスがTODOになっていません: want=%q, got=%q", wantStatus, task.Status)
	}
	if !task.CreatedAt.Equal(wantCreatedAt) {
		t.Fatalf("作成日時が指定した日時になっていません: want=%q, got=%q", wantCreatedAt, task.CreatedAt)
	}
	if !task.UpdatedAt.Equal(wantCreatedAt) {
		t.Fatalf("更新日時が指定した日時になっていません: want=%q, got=%q", wantCreatedAt, task.CreatedAt)
	}
}
