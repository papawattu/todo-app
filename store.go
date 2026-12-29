package main

import "sync"

// Todo is a single item.
type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Store is a thread-safe in-memory todo store.
type Store struct {
	mu     sync.Mutex
	nextID int
	items  map[int]Todo
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{items: make(map[int]Todo)}
}

// Create adds a new todo and returns it.
func (s *Store) Create(text string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	t := Todo{ID: s.nextID, Text: text}
	s.items[t.ID] = t
	return t
}

// List returns all todos in insertion (ID) order.
func (s *Store) List() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Todo, 0, len(s.items))
	for i := 1; i <= s.nextID; i++ {
		if t, ok := s.items[i]; ok {
			out = append(out, t)
		}
	}
	return out
}

// Complete toggles the done flag on a todo. Returns the todo and whether found.
func (s *Store) Complete(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.items[id]
	if !ok {
		return Todo{}, false
	}
	t.Done = !t.Done
	s.items[id] = t
	return t, true
}

// Delete removes a todo. Returns whether it was present.
func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}

// Get returns a todo by ID.
func (s *Store) Get(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.items[id]
	return t, ok
}
