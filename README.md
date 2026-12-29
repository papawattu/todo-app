# Todo App

A basic CRUD todo web app in Go (stdlib only, no external dependencies).
A single page lists todos; you can add a todo, mark one complete, and delete
one. Todos live in an in-memory store — no auth, no database.

## Run

Requires Go (tested with go 1.26).

```sh
go run .
```

or

```sh
go build -o todoapp .
./todoapp
```

The server listens on **http://localhost:8080** (documented port). Open that
URL in a browser to use the app.

## Test

```sh
go test ./...
```

The test suite (`server_test.go`) exercises the add, list, complete and
delete paths over HTTP using `net/http/httptest`.

## API

| Method | Path                    | Description                              |
|--------|-------------------------|------------------------------------------|
| GET    | `/`                     | Render the single-page todo list (HTML). |
| POST   | `/todos`                | Create a todo (`text` form/query param or raw body). Returns 201 + the new id. |
| POST   | `/todos/{id}/complete`  | Toggle a todo's done state. Redirects to `/` (303). |
| POST   | `/todos/{id}/delete`    | Delete a todo. Redirects to `/` (303).   |
| DELETE | `/todos/{id}`           | Delete a todo. Redirects to `/` (303).   |
| GET    | `/todos/{id}`           | Return a todo as JSON.                    |
