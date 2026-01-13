package repository

import (
	"database/sql"
	"example/Tasks-API-with-autotests/internal/task/model"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type Repo struct {
	db *sqlx.DB
}

// Интерфейс, который описывает все методы репозитория
type TaskRepository interface {
	FindAllTasks() ([]model.Task, error)
	FindTaskById(id int) (*model.Task, error)
	Create(data model.CreateTaskData) (*model.Task, error)
	Update(id int, data model.UpdateTaskData) (*model.Task, error)
	Delete(id int) error
}

func NewTaskRepository(db *sqlx.DB) *Repo {
	return &Repo{db: db}
}

// Возвращает все задачи из таблицы tasks
func (s *Repo) FindAllTasks() ([]model.Task, error) {
	var tasks []model.Task

	// SQL-запрос: выбираем все поля, сортируем по дате создания по убыванию
	query := `SELECT id, title, done, created_at FROM tasks ORDER BY created_at DESC;`

	// Выполняем запрос и сканируем результаты в слайс tasks
	err := s.db.Select(&tasks, query)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// Возвращает задачу по её ID
func (s *Repo) FindTaskById(id int) (*model.Task, error) {
	var task model.Task

	// SQL-запрос для поиска задачи по ID
	query := `SELECT * FROM tasks WHERE id = $1;`

	// Выполняем запрос и сканируем результат в структуру task
	err := s.db.Get(&task, query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf(`task with id %d not found`, id)
	}

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// Cоздаёт новую задачу с указанными данными
func (s *Repo) Create(data model.CreateTaskData) (*model.Task, error) {
	var task model.Task

	// SQL-запрос: вставляем новую задачу и сразу возвращаем все поля
	query := `INSERT INTO tasks (title) VALUES ($1) 
				RETURNING id, title, done, created_at;`

	// Выполняем запрос и сканируем результат в структуру task
	err := s.db.QueryRowx(query, data.Title).StructScan(&task)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

// Обновляет существующую задачу по ID
func (s *Repo) Update(id int, data model.UpdateTaskData) (*model.Task, error) {
	task, err := s.FindTaskById(id)
	if err != nil {
		return nil, err
	}

	// Слайсы для динамического SQL
	setParts := []string{}
	args := []interface{}{}
	argID := 1

	if data.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title=$%d", argID))
		args = append(args, *data.Title)
		argID++
		task.Title = *data.Title
	}

	if data.Done != nil {
		setParts = append(setParts, fmt.Sprintf("done=$%d", argID))
		args = append(args, *data.Done)
		argID++
		task.Done = *data.Done
	}

	if len(setParts) == 0 {
		// Если нечего обновлять, возвращаем текущую задачу
		return task, nil
	}

	// Формируем SQL
	query := fmt.Sprintf(
		"UPDATE tasks SET %s WHERE id=$%d RETURNING id, title, done, created_at",
		strings.Join(setParts, ", "),
		argID,
	)
	args = append(args, id)

	var updatedTask model.Task
	err = s.db.QueryRowx(query, args...).StructScan(&updatedTask)
	if err != nil {
		return nil, err
	}

	return &updatedTask, nil
}

// Удаляет существующую задачу по ID
func (s *Repo) Delete(id int) error {
	// SQL-запрос для удаления задачи по её ID
	query := `DELETE FROM tasks WHERE id = $1;`

	// Выполняем запрос к базе, подставляя id вместо $1
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	// Получаем количество строк, затронутых запросом DELETE
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	// Если ни одна строка не была удалена, значит задачи с таким id нет
	if rows == 0 {
		return fmt.Errorf(`task with id %d not found`, id)
	}

	return nil
}
