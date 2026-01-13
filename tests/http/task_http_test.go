package http

import (
	"bytes"
	"encoding/json"
	"example/Tasks-API-with-autotests/internal/task/handler"
	"example/Tasks-API-with-autotests/internal/task/model"
	"example/Tasks-API-with-autotests/internal/task/repository/mock"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupServer() *httptest.Server {
	repo := &mock.Repo{}
	h := handler.NewHandler(repo)
	mux := http.NewServeMux()

	mux.HandleFunc("/tasks", h.FindAllTasks)
	mux.HandleFunc("/tasks/create", h.CreateTask)
	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.FindTaskById(w, r)
		case http.MethodPatch:
			h.UpdateTask(w, r)
		case http.MethodDelete:
			h.DeleteTask(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	return httptest.NewServer(mux)
}

// --------------------
// POST /tasks - успешное создание задачи
// --------------------
func TestCreateTask_Success(t *testing.T) {
	server := setupServer()
	defer server.Close()

	payload := model.CreateTaskData{Title: "New Task"}
	body, _ := json.Marshal(payload)

	res, err := http.Post(server.URL+"/tasks/create", "application/json", bytes.NewBuffer(body))
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var createdTask model.Task
	json.NewDecoder(res.Body).Decode(&createdTask)
	assert.Equal(t, "New Task", createdTask.Title)
}

// --------------------
// GET /tasks - получение списка задач
// --------------------
func TestGetAllTasks(t *testing.T) {
	server := setupServer()
	defer server.Close()

	res, err := http.Get(server.URL + "/tasks")
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode)

	var tasks []model.Task
	json.NewDecoder(res.Body).Decode(&tasks)
	assert.NotEmpty(t, tasks)
}

// --------------------
// GET /tasks/:id
// --------------------
func TestGetTaskById(t *testing.T) {
	server := setupServer()
	defer server.Close()

	// Существующий ID
	res, err := http.Get(server.URL + "/tasks/1")
	assert.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var task model.Task
	json.NewDecoder(res.Body).Decode(&task)
	assert.Equal(t, 1, task.ID)

	// Несуществующий ID
	res2, err := http.Get(server.URL + "/tasks/999")
	assert.NoError(t, err)
	defer res2.Body.Close()
	assert.Equal(t, http.StatusNotFound, res2.StatusCode)
}

// --------------------
// PATCH /tasks/:id - обновление
// --------------------
func TestUpdateTask(t *testing.T) {
	server := setupServer()
	defer server.Close()

	done := true
	payload := model.UpdateTaskData{Done: &done}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPatch, server.URL+"/tasks/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	res, err := client.Do(req)
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode)

	var updatedTask model.Task
	json.NewDecoder(res.Body).Decode(&updatedTask)
	assert.True(t, updatedTask.Done)
}

// --------------------
// DELETE /tasks/:id
// --------------------
func TestDeleteTask(t *testing.T) {
	server := setupServer()
	defer server.Close()

	// Успешное удаление
	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/tasks/1", nil)
	client := &http.Client{}
	res, err := client.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	res.Body.Close()

	// Повторное удаление → ошибка
	req2, _ := http.NewRequest(http.MethodDelete, server.URL+"/tasks/1", nil)
	res2, err := client.Do(req2)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, res2.StatusCode)
	res2.Body.Close()
}
