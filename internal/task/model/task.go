package model

import "time"

type Task struct {
	ID        int       `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Done      bool      `json:"done" db:"done"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateTaskData struct {
	Title string `json:"title" db:"title"`
}

type UpdateTaskData struct {
	Title *string `json:"title" db:"title"`
	Done  *bool   `json:"done" db:"done"`
}
