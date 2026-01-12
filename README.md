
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

#### 3. Configure Environment Variables

#### 4. Apply Database Migrations

#### 5. Run API

#### 6. Test API

#### 7. Run Auto Tests


## 📂 Project Structure

```
tasks-api-with-autotests/
├── core/
└── README.md
```  


## 🛠️ Available Commands

