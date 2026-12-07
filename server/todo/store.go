package todo

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a todo id is not in the store.
var ErrNotFound = errors.New("todo not found")

// Store keeps todos in memory, keyed by id. List order is newest created first.
type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Todo
}

// NewStore returns an empty store. Ids start at 1.
func NewStore() *Store {
	return &Store{
		nextID: 1,
		items:  make(map[int]Todo),
	}
}

// Create stores a todo under its id and returns it. The new item is first in List.
func (s *Store) Create(title, description string, completed bool) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	item := Todo{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Completed:   completed,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.nextID++
	s.items[item.ID] = item
	return item
}

// List returns every todo, newest created first. The slice is a copy.
func (s *Store) List() []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Todo, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// Update replaces the mutable fields of an existing todo.
func (s *Store) Update(id int, title, description string, completed bool) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	item.Title = title
	item.Description = description
	item.Completed = completed
	item.UpdatedAt = time.Now().UTC()
	s.items[id] = item
	return item, nil
}

// Delete removes a todo by id.
func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
