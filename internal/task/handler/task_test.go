package handler

import (
	"encoding/json"
	"example/Tasks-API-with-autotests/internal/task/model"
	"example/Tasks-API-with-autotests/internal/task/repository/mock"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandler_FindTaskById(t *testing.T) {
	// Используем мок
	repo := &mock.Repo{}
	handler := NewHandler(repo)

	// Тестируем существующую задачу
	req := httptest.NewRequest("GET", "/tasks/1", nil)
	w := httptest.NewRecorder()
	handler.FindTaskById(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var taskResp model.Task
	json.NewDecoder(resp.Body).Decode(&taskResp)
	assert.Equal(t, 1, taskResp.ID)
	assert.Equal(t, "Test Task 1", taskResp.Title)

	// Тестируем несуществующую задачу
	req2 := httptest.NewRequest("GET", "/tasks/999", nil)
	w2 := httptest.NewRecorder()
	handler.FindTaskById(w2, req2)

	resp2 := w2.Result()
	assert.Equal(t, http.StatusNotFound, resp2.StatusCode)

	var errResp map[string]string
	json.NewDecoder(resp2.Body).Decode(&errResp)
	assert.Equal(t, "Task not found", errResp["error"])
}
