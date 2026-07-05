package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/miuratouya/go-rest-api/internal/task"
)

type Handler struct {
	taskService task.Service
}

func (h *Handler) healthz(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listTasks(c *gin.Context) {
	filter, err := readFilter(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}

	tasks, err := h.taskService.List(c.Request.Context(), filter)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, map[string]any{"tasks": tasks})
}

func (h *Handler) getTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	currentTask, err := h.taskService.Get(c.Request.Context(), id)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, currentTask)
}

func (h *Handler) createTask(c *gin.Context) {
	var input task.CreateInput
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	createdTask, err := h.taskService.Create(c.Request.Context(), input)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusCreated, createdTask)
}

func (h *Handler) updateTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	var input task.UpdateInput
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	updatedTask, err := h.taskService.Update(c.Request.Context(), id, input)
	if err != nil {
		handleTaskError(c, err)
		return
	}

	writeJSON(c, http.StatusOK, updatedTask)
}

func (h *Handler) deleteTask(c *gin.Context) {
	id, err := parseTaskID(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	if err := h.taskService.Delete(c.Request.Context(), id); err != nil {
		handleTaskError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func handleTaskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, task.ErrInvalidTask):
		writeError(c, http.StatusBadRequest, "invalid_task", err.Error())
	case errors.Is(err, task.ErrTaskNotFound):
		writeError(c, http.StatusNotFound, "task_not_found", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "internal_server_error", "internal server error")
	}
}

func readFilter(c *gin.Context) (task.Filter, error) {
	query := c.Request.URL.Query()
	filter := task.Filter{}

	if rawStatus := query.Get("status"); rawStatus != "" {
		status := task.Status(rawStatus)
		if err := status.Validate(); err != nil {
			return task.Filter{}, err
		}
		filter.Status = &status
	}

	if rawLimit := query.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			return task.Filter{}, fmt.Errorf("limit must be an integer: %w", err)
		}
		filter.Limit = limit
	}

	return filter, nil
}

func parseTaskID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("path parameter id must be an integer: %w", err)
	}

	return id, nil
}

func decodeJSON(c *gin.Context, destination any) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("request body must contain a single JSON object: %w", err)
	}

	return errors.New("request body must contain a single JSON object")
}

func writeJSON(c *gin.Context, statusCode int, payload any) {
	c.JSON(statusCode, payload)
}

func writeError(c *gin.Context, statusCode int, code, message string) {
	writeJSON(c, statusCode, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
