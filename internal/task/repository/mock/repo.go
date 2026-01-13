package mock

import (
	"example/Tasks-API-with-autotests/internal/task/model"
	"example/Tasks-API-with-autotests/internal/task/repository"
	"fmt"
	"time"
)

// Проверка, что мок реализует интерфейс
var _ repository.TaskRepository = (*Repo)(nil)

type Repo struct{}

func (m *Repo) FindAllTasks() ([]model.Task, error) {
	return []model.Task{
		{
			ID:        1,
			Title:     "Test Task 1",
			Done:      false,
			CreatedAt: time.Now(),
		},
		{
			ID:        2,
			Title:     "Test Task 2",
			Done:      true,
			CreatedAt: time.Now(),
		},
	}, nil
}

func (m *Repo) FindTaskById(id int) (*model.Task, error) {
	if id == 1 {
		return &model.Task{
			ID:        1,
			Title:     "Test Task 1",
			Done:      false,
			CreatedAt: time.Now(),
		}, nil
	}
	return nil, fmt.Errorf("task with id %d not found", id)
}

func (m *Repo) Create(data model.CreateTaskData) (*model.Task, error) {
	return &model.Task{
		ID:        3,
		Title:     data.Title,
		Done:      false,
		CreatedAt: time.Now(),
	}, nil
}

func (m *Repo) Update(id int, data model.UpdateTaskData) (*model.Task, error) {
	return &model.Task{
		ID:        id,
		Title:     "Updated Title",
		Done:      true,
		CreatedAt: time.Now(),
	}, nil
}

func (m *Repo) Delete(id int) error {
	if id == 999 {
		return fmt.Errorf("task with id %d not found", id)
	}
	return nil
}
