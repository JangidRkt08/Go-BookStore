# Go-BookStore

A small RESTful Book Store API implemented in Go. This project demonstrates a simple MVC-like structure using Gorilla Mux for routing and GORM (MySQL dialect) for database access. It implements basic CRUD operations for a Book model and is intended as a learning / starter project.

---

## Table of contents
- [Project structure](#project-structure)
- [Requirements](#requirements)
- [Quick start (local)](#quick-start-local)
- [Configuration / Database](#configuration--database)
- [API Endpoints](#api-endpoints)
- [Request / Response examples](#request--response-examples)
- [Model](#model)
- [Notes & suggestions](#notes--suggestions)
- [Contributing](#contributing)
- [License & contact](#license--contact)

---

## Project structure (key files)
- `cmd/main/main.go` — program entry; starts HTTP server on `localhost:8080` and registers routes.
- `pkg/config/app.go` — GORM + MySQL connection (Connect and GetDB).
- `pkg/models/book.go` — Book model and DB access functions (CreateBook, GetAllBooks, GetBookById, DeleteBook).
- `pkg/controllers/book-controller.go` — HTTP handlers (GetBook, GetBookById, CreateBook, UpdateBook, DeleteBook).
- `pkg/routes/bookstore-route.go` — Route registration using `github.com/gorilla/mux`.
- `pkg/utils/utils.go` — helper to parse JSON request bodies.

---

## Requirements
- Go 1.16+ (use a recent stable Go version)
- MySQL server (or change config to use another DB)
- git

Dependencies used in the code:
- github.com/gorilla/mux
- github.com/jinzhu/gorm
- github.com/jinzhu/gorm/dialects/mysql

---

## Quick start (local)
1. Clone the repo
   git clone https://github.com/JangidRkt08/Go-BookStore.git
   cd Go-BookStore

2. Download modules:
   go mod download

3. Create a MySQL database matching the connection string (see Configuration below) or update the connection string in `pkg/config/app.go`.

4. Run the server:
   go run ./cmd/main

   The server listens on: http://localhost:8080

---

## Configuration / Database
Default DB connection is hardcoded in `pkg/config/app.go`:

gorm.Open("mysql","root:ravi1007@/simplerest?charset=utf8&parseTime=True&loc=Local")

This uses:
- user: `Your username`
- password: `Your Password`
- database: `Database Name`

Update the connection string to match your environment or move credentials to environment variables before running.

On startup, `pkg/models` init() calls `db.AutoMigrate(&Book{})` which will create the books table if it doesn't exist.

---

## API Endpoints
Routes are registered in `pkg/routes/bookstore-route.go`:

- POST   /book/            — Create a new book
- GET    /book/            — List all books
- GET    /book/{bookId}    — Get a single book by ID
- PUT    /book/{bookId}    — Update an existing book by ID
- DELETE /book/{bookId}    — Delete a book by ID

Notes:
- All handlers return JSON and set `Content-Type: application/json`.
- The Create handler currently returns HTTP 200. Consider returning 201 Created for creations.

---

## Request / Response examples

Create a book (POST /book/)
curl -X POST http://localhost:8080/book/ \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Go Programming Language",
    "author": "Alan A. A. Donovan",
    "publication": "Addison-Wesley"
  }'

Response (as implemented): 200 OK with created book JSON (GORM will include metadata fields like ID, CreatedAt).

List books (GET /book/)
curl http://localhost:8080/book/

Example response:
[
  {
    "ID": 1,
    "CreatedAt": "2025-11-13T05:48:13Z",
    "UpdatedAt": "2025-11-13T05:48:13Z",
    "DeletedAt": null,
    "name": "The Go Programming Language",
    "author": "Alan A. A. Donovan",
    "publication": "Addison-Wesley"
  }
]

Get a book by ID (GET /book/{bookId})
curl http://localhost:8080/book/1

Update a book (PUT /book/{bookId})
curl -X PUT http://localhost:8080/book/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "The Go Programming Language (Updated)",
    "author": "A. Donovan",
    "publication": "Addison-Wesley Professional"
  }'

Delete a book (DELETE /book/{bookId})
curl -X DELETE http://localhost:8080/book/1

---

## Model
Defined in `pkg/models/book.go` using GORM's `Model`:

type Book struct{
  gorm.Model           // includes ID, CreatedAt, UpdatedAt, DeletedAt
  Name string `json:"name"`
  Author string `json:"author"`
  Publicaton string `json:"publication"`
}

Important: The struct field is spelled `Publicaton` (missing an "i") but the JSON tag is `"publication"`. Use the `publication` key when sending JSON. Consider renaming the field to `Publication` and updating DB/migrations for clarity.

---

## Notes & suggestions
- Hardcoded DB credentials: move to environment variables (e.g., using `os.Getenv`) for security and flexibility.
- Field name typo: `Publicaton` → `Publication`. Fix in model, controllers, and DB migrations.
- Error handling is minimal: handlers often ignore DB or parse errors. Add proper error handling and return meaningful HTTP status codes (4xx/5xx).
- Create returns 200 OK; consider returning 201 Created on successful resource creation.
- Consider upgrading to GORM v2 (`gorm.io/gorm`) for long-term maintenance.
---

