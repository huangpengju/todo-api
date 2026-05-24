package model

import (
	"sync"
	"time"
	"todo/internal/types"
)

type TodoStore struct {
	mu     sync.RWMutex
	todos  map[int64]*types.Todo
	nextID int64
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[int64]*types.Todo),
		nextID: 1,
	}
}

func (s *TodoStore) Create(title, description string, status int) *types.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Unix()
	todo := &types.Todo{
		Id:          s.nextID,
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.todos[s.nextID] = todo
	s.nextID++
	return cloneTodo(todo)
}

func cloneTodo(todo *types.Todo) *types.Todo {
	copied := *todo
	return &copied
}

func (s *TodoStore) List(statusFilter *int) ([]types.Todo, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]types.Todo, 0, len(s.todos))

	for _, todo := range s.todos {
		if statusFilter != nil && todo.Status != *statusFilter {
			continue
		}
		list = append(list, *cloneTodo(todo))
	}
	return list, int64(len(list))
}

func (s *TodoStore) Update(id int64, title, description *string, status *int) (*types.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	if !ok {
		return nil, false
	}
	if title != nil {
		todo.Title = *title
	}
	if description != nil {
		todo.Description = *description
	}
	if status != nil {
		todo.Status = *status
	}
	todo.UpdatedAt = time.Now().Unix()
	return cloneTodo(todo), true
}

func (s *TodoStore) Get(id int64) (*types.Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, ok := s.todos[id]
	if !ok {
		return nil, false
	}
	return cloneTodo(todo), true
}

func (s *TodoStore) Delete(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return false
	}
	delete(s.todos, id)
	return true
}
