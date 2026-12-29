package main

import (
	"html"
	"net/http"
	"strconv"
	"strings"
)

// Server holds app state and exposes HTTP handlers.
type Server struct {
	Store *Store
}

// NewServer returns a Server backed by the given store.
func NewServer(s *Store) *Server {
	return &Server{Store: s}
}

// Mux wires all routes for the app.
//
// It registers explicit patterns for the two "action" endpoints
// (POST /todos/{id}/complete and POST /todos/{id}/delete) so they win over
// the wildcard /todos/ prefix under Go 1.22+ ServeMux route matching; the
// wildcard then handles GET /todos/{id} (JSON) and DELETE /todos/{id}.
func (srv *Server) Mux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", srv.handleIndex)
	mux.HandleFunc("/todos", srv.handleTodos)
	mux.HandleFunc("POST /todos/{id}/complete", srv.handleComplete)
	mux.HandleFunc("POST /todos/{id}/delete", srv.handleDelete)
	mux.HandleFunc("/todos/", srv.handleTodoByID)
	return mux
}

// handleIndex renders the single page listing todos with an add form.
func (srv *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	items := srv.Store.List()
	var rows strings.Builder
	for _, t := range items {
		cls := ""
		if t.Done {
			cls = " done"
		}
		rows.WriteString("<li class='todo" + cls + "'>" +
			"<span class='text'>" + html.EscapeString(t.Text) + "</span> " +
			"<form method='post' action='/todos/" + strconv.Itoa(t.ID) + "/complete'>" +
			"<button>Complete</button></form> " +
			"<form method='post' action='/todos/" + strconv.Itoa(t.ID) + "/delete'>" +
			"<button>Delete</button></form></li>")
	}
	body := `<html><head><meta charset="utf-8"><title>Todos</title>
<style>li.done .text{text-decoration:line-through;opacity:.6}li.todo{margin:4px 0}</style>
</head><body>
<h1>Todos</h1>
<form method="post" action="/todos">
<input name="text" placeholder="New todo..." required>
<button>Add</button>
</form>
<ul>
` + rows.String() + `
</ul>
</body></html>`
	_, _ = w.Write([]byte(body))
}

// handleTodos creates a new todo (POST with "text" param, query param, or body text).
func (srv *Server) handleTodos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	text := r.FormValue("text")
	if text == "" {
		text = strings.TrimSpace(readBody(r))
	}
	text = strings.TrimSpace(text)
	if text == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("missing todo text"))
		return
	}
	t := srv.Store.Create(text)
	w.Header().Set("Location", "/")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(strconv.Itoa(t.ID)))
}

// handleComplete toggles the done flag: POST /todos/{id}/complete.
func (srv *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	if _, ok := srv.Store.Complete(id); !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Location", "/")
	w.WriteHeader(http.StatusSeeOther)
}

// handleDelete removes a todo: POST /todos/{id}/delete.
func (srv *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	if !srv.Store.Delete(id) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Location", "/")
	w.WriteHeader(http.StatusSeeOther)
}

// handleTodoByID handles the remaining /todos/{id} paths:
// DELETE /todos/{id} and GET /todos/{id} (JSON).
func (srv *Server) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodDelete:
		if !srv.Store.Delete(id) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Location", "/")
		w.WriteHeader(http.StatusSeeOther)
	case http.MethodGet:
		t, ok := srv.Store.Get(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, t)
	default:
		http.NotFound(w, r)
	}
}

// writeJSON writes v as JSON with the correct content type.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = jsonEncode(w, v)
}

// readBody reads the request body up to a small limit.
func readBody(r *http.Request) string {
	const max = 8 << 10
	var sb strings.Builder
	buf := make([]byte, 1024)
	for sb.Len() < max {
		n, err := r.Body.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return sb.String()
}
