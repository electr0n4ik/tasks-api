package memory

import (
	"sort"
	"sync"
	"time"

	"tasks-api/internal/models"
	"tasks-api/internal/storage"
)

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]models.Task
}

func New() *Store {
	return &Store{
		nextID: 1,
		items:  make(map[int]models.Task),
	}
}

func (s *Store) List() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Task, 0, len(s.items))
	for _, task := range s.items {
		result = append(result, task)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (s *Store) Create(task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++
	if task.CreatedAt == "" {
		task.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.items[task.ID] = task
	return task, nil
}

func (s *Store) Get(id int) (models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.items[id]
	return task, ok
}

func (s *Store) Update(id int, task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.items[id]
	if !ok {
		return models.Task{}, storage.ErrNotFound
	}
	task.ID = id
	if task.CreatedAt == "" {
		task.CreatedAt = existing.CreatedAt
	}
	s.items[id] = task
	return task, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return storage.ErrNotFound
	}
	delete(s.items, id)
	return nil
}
