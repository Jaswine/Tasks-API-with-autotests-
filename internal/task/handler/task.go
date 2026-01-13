package handler

import (
	"encoding/json"
	"example/Tasks-API-with-autotests/internal/task/model"
	"example/Tasks-API-with-autotests/internal/task/repository"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	store *repository.Repo
}

func NewHandler(store *repository.Repo) *Handler {
	return &Handler{store: store}
}
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func (h *Handler) FindAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.FindAllTasks()

	if err != nil {
		log.Println("Error in FindAllTasks:", err)
		respondWithError(w, http.StatusInternalServerError, "Error receiving tasks")
		return
	}

	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handler) FindTaskById(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	id, err := strconv.Atoi(idStr)

	if err != nil {
		log.Println("Error in FindTaskById:", err)
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, err := h.store.FindTaskById(id)

	if err != nil {
		log.Println("Error in FindTaskById:", err)
		respondWithError(w, http.StatusNotFound, "Task not found")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var data model.CreateTaskData

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		log.Println("Error in CreateTask:", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if strings.TrimSpace(data.Title) == "" {
		log.Println("Error in CreateTask: title is required")
		respondWithError(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if len(data.Title) < 3 {
		log.Println("Error in CreateTask: title is too short")
		respondWithError(w, http.StatusBadRequest, "Title is too short")
		return
	}

	if len(data.Title) > 255 {
		log.Println("Error in CreateTask: title is too long")
		respondWithError(w, http.StatusBadRequest, "Title is too long")
		return
	}

	task, err := h.store.Create(data)
	if err != nil {
		log.Println("Error in CreateTask:", err)
		respondWithError(w, http.StatusInternalServerError, "Error creating task")
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Println("Error in UpdateTask:", err)
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var data model.UpdateTaskData

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		log.Println("Error in UpdateTask:", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if data.Title != nil && strings.TrimSpace(*data.Title) != "" {
		log.Println("Error in UpdateTask: title is required")
		respondWithError(w, http.StatusBadRequest, "Invalid task title")
		return
	}

	task, err := h.store.Update(id, data)
	if err != nil {
		log.Println("Error in UpdateTask:", err)
		respondWithError(w, http.StatusInternalServerError, "Error updating task")
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Println("Error in DeleteTask:", err)
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	err = h.store.Delete(id)
	if err != nil {
		log.Println("Error in DeleteTask:", err)
		respondWithError(w, http.StatusInternalServerError, "Error deleting task")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
