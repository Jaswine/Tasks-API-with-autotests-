
# Tasks API


## 🗃️ Architecture

### Tables

| Table name    | Type       | Description                                           |
|---------------|------------| ------------------------------------------------------|
| `id`          | int        | Unique identifier                                     |
| `title`       | varchar    | Task title/short description                          |
| `done`        | bool       | Task completion flag (true - completed, false - not)  |
| `created_at`  | datetime   | Creation date and time                                |

### Endpoints

- POST /tasks — создать задачу
- GET /tasks — получить список задач
- GET /tasks/:id — получить задачу по id
- PATCH /tasks/:id — обновить задачу (например, статус)
- DELETE /tasks/:id — удалить задачу


## 🚀 Quick Start

#### 1. Prerequisites

- Go
- PostgreSQL

#### 2. Install Dependencies

#### 3. Apply Database Migrations

> sudo -u postgres psql -d tasks_api -f migrations/01_init.sql

#### 4. Run API

> go run cmd/api/main.go

#### 5. Test API

API: Open http://localhost:8080/tasks to view API

#### 6. Run Tests

> go test ./...

or 

> go test -v ./...

## Краткий список того, что покрыто

[+] - Функциональные сценарии (через HTTP)
[+] - Негативные и edge-кейсы
[+] - Unit-тест (для handler немного и utils)


# 📍 Test cases

## Integration / E2E Tests 

### Repository.Create() - Создание задачи (/tasks)

**Описание**: Создание новой задачи в таблице `tasks`. 

1. **Успешное создание задачи**
    - **Given** Корректный JSON с полем `title`
    - **When** Выполнен POST запрос на `/tasks`
    - **Then** HTTP код ответа = 201 Created 
    - **And** JSON в ответе содержит все поля (`id`, `title`, `done`, `created_at`)
    - **And** Поле `title` совпадает с переданным
    - **And** Поле `done` = false по умолчанию
    - **And** Ошибок нет
    - **And** Задача реально добавлена в базу (`SELECT * FROM tasks WHERE id = returned_id`)

### Repository.FindAllTasks() - Получение списка задач (/tasks)

**Описание**: Проверка получения списка задач после создания хотя бы одной задачи.

1. **В базе есть задачи (успешный случай)**
    - **Given** В базе есть хотя бы одна созданная задача
    - **When** Выполнен GET запрос на `/tasks`
    - **Then** HTTP код ответа = 200 OK
    - **And** В JSON присутствует ранее созданная задача
    - **And** Все поля корректны

### Repository.FindTaskById() - Получение задачи по ID (/tasks/:id)

1. **Существующий ID**
   - **Given** Существует задача с определённым `id`
   - **When** Выполнен GET запрос на `/tasks/:id`
   - **Then** HTTP код ответа = 200 OK
   - **And** JSON содержит корректные поля задачи

2. **Несуществующий ID**
   - **Given** Задачи с переданным `id` нет в базе
   - **When** Выполнен GET запрос на `/tasks/:id`
   - **Then** HTTP код ответа = 404 Not Found
   - **And** JSON содержит поле `"error"` с сообщением о том, что задача не найдена

### Обновление задачи (PATCH /tasks/:id)

1. **Проверка обновления полей задачи, например статуса `done`**
   - **Given** Существует задача с определённым `id`
   - **And** Передан JSON с изменениями (например `"done": true`)
   - **When** Выполнен PATCH запрос на `/tasks/:id`
   - **Then** HTTP код ответа = 200 OK
   - **And** JSON ответа содержит обновлённые значения
   - **And** В базе задача действительно обновлена

#### Удаление задачи (DELETE /tasks/:id)

1. **Успешное удаление**
   - **Given** Существует задача с определённым `id`
   - **When** Выполнен DELETE запрос на `/tasks/:id`
   - **Then** HTTP код ответа = 200 OK (или 204 No Content)
   - **And** Задача удалена из базы

2. **Повторное удаление**
   - **Given** Задача с этим `id` уже удалена
   - **When** Выполнен DELETE запрос на `/tasks/:id`
     - **Then** HTTP код ответа = 404 Not Found
   - **And** JSON содержит поле `"error"` с сообщением о том, что задача не найдена


## Integration / E2E Tests (HTTP) — Negative & Edge Cases

**Описание**: Проверка поведения API при некорректных данных или сценариях.

#### 1. Создание задачи с пустым или слишком коротким `title`

- **Given** Передан JSON с пустым `title` или строкой из пробелов
- **When** Выполнен POST запрос на `/tasks`
- **Then** HTTP код ответа = 400 Bad Request
- **And** JSON содержит поле `"error"` с сообщением о некорректных данных
- **And** Задача не добавляется в базу

#### 2. Создание задачи с некорректным JSON

- **Given** Передан запрос с неверным JSON (например `{title: "task"` без закрывающей скобки)
- **When** Выполнен POST запрос на `/tasks`
- **Then** HTTP код ответа = 400 Bad Request
- **And** JSON содержит поле `"error"` с сообщением о некорректном формате запроса
- **And** Задача не добавляется в базу

#### 3. Запрос к несуществующему endpoint

- **Given** URL запроса не соответствует зарегистрированным маршрутам (например `/taskss` или `/invalid`)
- **When** Выполнен любой HTTP запрос
- **Then** HTTP код ответа = 404 Not Found
- **And** JSON содержит поле `"error"` с сообщением о том, что endpoint не найден

#### 4. Запрос с некорректным `id`

**Сценарий 4.1 — нечисловой `id`**

- **Given** В URL передан некорректный `id` (например `/tasks/abc`)
- **When** Выполнен GET, PATCH или DELETE запрос
- **Then** HTTP код ответа = 400 Bad Request
- **And** JSON содержит поле `"error"` с сообщением о некорректном id

**Сценарий 4.2 — несуществующий `id`**

- **Given** В URL передан id, которого нет в базе
- **When** Выполнен GET, PATCH или DELETE запрос
- **Then** HTTP код ответа = 404 Not Found
- **And** JSON содержит поле `"error"` с сообщением о том, что задача не найдена


## Unit Tests

Цель: проверить отдельные функции/методы, не трогая базу или HTTP.

### Handler

### Handler.FindAllTasks()

**Description**: Unit-тестирование HTTP-хэндлера FindAllTasks с моком репозитория.

#### Сценарии

1. **Успешное получение всех задач**
   - **Given** Мок `store.FindAllTasks()` возвращает слайс из 3 задач
   - **When** Вызван метод `Handler.FindAllTasks(w, r)`
   - **Then** HTTP-статус = 200 OK
   - **And** JSON-тело содержит 3 задачи
   - **And** Каждая задача имеет поля id, title, done, created_at
   - **And** Ошибок нет

2. **Ошибка получения задач из репозитория**
   - **Given** Мок `store.FindAllTasks()` возвращает ошибку (например, connection error)
   - **When** Вызван метод `Handler.FindAllTasks(w, r)`
   - **Then** HTTP-статус = 500 Internal Server Error
   - **And** JSON-тело содержит поле `"error": "Error receiving tasks"`
   - **And** Задачи не возвращаются


### Handler.FindTaskById()

**Description**: Unit-тестирование HTTP-хэндлера FindTaskById с моком репозитория.

#### Сценарии

1. **Успешное получение задачи по ID**
   - **Given** URL запроса `/tasks/1`
   - **And** Мок `store.FindTaskById(1)` возвращает задачу с id=1, title="Task 1", done=false
   - **When** Вызван метод `Handler.FindTaskById(w, r)`
   - **Then** HTTP-статус = 200 OK
   - **And** JSON-тело содержит task с id=1, title="Task 1", done=false
   - **And** Ошибок нет

2. **Некорректный ID (не число)**
   - **Given** URL запроса `/tasks/abc`
   - **When** Вызван метод `Handler.FindTaskById(w, r)`
   - **Then** HTTP-статус = 400 Bad Request
   - **And** JSON-тело содержит поле `"error": "Invalid task ID"`

3. **Задача не найдена в репозитории**
   - **Given** URL запроса `/tasks/999`
   - **And** Мок `store.FindTaskById(999)` возвращает ошибку "task not found"
   - **When** Вызван метод `Handler.FindTaskById(w, r)`
   - **Then** HTTP-статус = 404 Not Found
   - **And** JSON-тело содержит поле `"error": "Task not found"`


### Handler.CreateTask()

**Description**: Unit-тестирование HTTP-хэндлера CreateTask с моком репозитория и проверкой всех ветвей валидации.

#### Сценарии

1. **Успешное создание задачи**
   - **Given** Пользователь отправляет JSON `{"title":"Task 1"}`
   - **And** Мок `store.Create(data)` возвращает созданную задачу с id=1, title="Task 1", done=false
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 201 Created
   - **And** JSON-тело содержит task с id=1, title="Task 1", done=false
   - **And** Ошибок нет

2. **Некорректный JSON**
   - **Given** Пользователь отправляет некорректный JSON (например, `"title":`)
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 400 Bad Request
   - **And** JSON-тело содержит поле `"error": "Invalid request data"`

3. **Пустой title**
   - **Given** Пользователь отправляет JSON `{"title":""}`
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 400 Bad Request
   - **And** JSON-тело содержит поле `"error": "Invalid request data"`

4. **Слишком короткий title**
   - **Given** Пользователь отправляет JSON `{"title":"a"}`
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 400 Bad Request
   - **And** JSON-тело содержит поле `"error": "Title is too short"`

5. **Слишком длинный title**
   - **Given** Пользователь отправляет JSON с title длиной > 255 символов
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 400 Bad Request
   - **And** JSON-тело содержит поле `"error": "Title is too long"`

6. **Ошибка репозитория**
   - **Given** Пользователь отправляет JSON `{"title":"Task 1"}`
   - **And** Мок `store.Create(data)` возвращает ошибку (например, connection error)
   - **When** Вызван метод `Handler.CreateTask(w, r)`
   - **Then** HTTP-статус = 500 Internal Server Error
   - **And** JSON-тело содержит поле `"error": "Error creating task"`


### Repository

### Repository.FindAllTasks()

**Описание**: Поиск всех задач. Проверка позитивных и негативных кейсов.

1. **В базе есть задачи (успешный случай)**
   - **Given** SQL-запрос возвращает 3 задачи с корректными полями (id, title, done, created_at)
   - **When** Вызван метод `FindAllTasks()`
   - **Then** Метод возвращает слайс из 3 задач
   - **And** Все поля задач корректны
   - **And** Ошибок нет

2. **Произошла ошибка базы данных**
   - **Given** SQL-запрос возвращает ошибку (например, connection error)
   - **When** Вызван метод `FindAllTasks()`
   - **Then** Метод возвращает ошибку
   - **And** Слайс задач = nil


### Repository.Create()

**Описание**: Создание новой задачи. Проверка позитивных и негативных кейсов.

#### Сценарии

1. **Успешное создание задачи**
   - **Given** SQL возвращает одну строку с Task (id, title, done, created_at)
   - **When** Вызван метод `TaskRepository.Create()`
   - **Then** Метод возвращает Task с корректными полями
   - **And** Ошибок нет

2. **Ошибка базы данных**
   - **Given** SQL возвращает ошибку (например, connection error)
   - **When** Вызван метод `TaskRepository.Create()`
   - **Then** Метод возвращает эту ошибку


### Repository.FindTaskById()

**Описание:** Получение задачи по её ID. Проверка позитивных и негативных кейсов.

#### Сценарии

1. **Получение существующей задачи**
   - **Given:** В базе есть задача с id = 1, title = "Task 1", done = false
   - **When:** Вызван метод `FindTaskById(1)`
   - **Then:** Метод возвращает задачу с id = 1
      - title = "Task 1"
      - done = false
      - created_at не пустой
      - Ошибок нет

2. **Задача не найдена**
   - **Given** Метод вызывается с несуществующим id = 999
   - **When** SQL возвращает `sql.ErrNoRows`
   - **Then** Метод возвращает ошибку "task with id 999 not found"
   - **And** Task = nil

3. **Произошла ошибка базы**
   - **Given** Метод вызывается с id = 1
   - **When** SQL возвращает произвольную ошибку (например, connection error)
   - **Then** Метод возвращает эту ошибку
   - **And** Task = nil
