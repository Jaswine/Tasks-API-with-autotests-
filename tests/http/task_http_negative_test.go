package http

import (
	"bytes"
	"encoding/json"
	"example/Tasks-API-with-autotests/internal/task/handler"
	"example/Tasks-API-with-autotests/internal/task/model"
	"example/Tasks-API-with-autotests/internal/task/repository/mock"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// --------------------
// Настройка минимального сервера с моками
// --------------------
func setupNegativeServer() *httptest.Server {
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
// POST /tasks - пустой title
// --------------------
func TestCreateTask_EmptyTitle(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	payload := model.CreateTaskData{Title: ""}
	body, _ := json.Marshal(payload)

	res, err := http.Post(server.URL+"/tasks/create", "application/json", bytes.NewBuffer(body))
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	data, _ := io.ReadAll(res.Body)
	assert.Contains(t, string(data), "Title is empty")
}

// --------------------
// POST /tasks - слишком короткий title
// --------------------
func TestCreateTask_ShortTitle(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	payload := model.CreateTaskData{Title: "Hi"} // допустим, минимальная длина 3
	body, _ := json.Marshal(payload)

	res, err := http.Post(server.URL+"/tasks/create", "application/json", bytes.NewBuffer(body))
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	data, _ := io.ReadAll(res.Body)
	assert.Contains(t, string(data), "Title is too short")
}

// --------------------
// POST /tasks - невалидный JSON
// --------------------
func TestCreateTask_InvalidJSON(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	body := bytes.NewBufferString("{ invalid json }")
	res, err := http.Post(server.URL+"/tasks/create", "application/json", body)
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	data, _ := io.ReadAll(res.Body)
	assert.Contains(t, string(data), "Invalid request data")
}

// --------------------
// GET /tasks/:id - некорректный id
// --------------------
func TestGetTaskById_InvalidID(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	res, err := http.Get(server.URL + "/tasks/abc") // не число
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	data, _ := io.ReadAll(res.Body)
	assert.Contains(t, string(data), "Invalid task ID")
}

// --------------------
// GET /tasks/:id - несуществующий id
// --------------------
func TestGetTaskById_NotFound(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	res, err := http.Get(server.URL + "/tasks/999")
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusNotFound, res.StatusCode)
	data, _ := io.ReadAll(res.Body)
	assert.Contains(t, string(data), "Task not found")
}

// --------------------
// Запрос к несуществующему endpoint
// --------------------
func TestUnknownEndpoint(t *testing.T) {
	server := setupNegativeServer()
	defer server.Close()

	res, err := http.Get(server.URL + "/unknown")
	assert.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}
