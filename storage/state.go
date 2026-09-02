package storage

import (
	"sync"
)

type TaskData struct {
	Status      string
	Date        string
	Description string
	Category    string
	From        string
	To          string
}
type TaskWithRow struct {
	RowNumber int
	Task      TaskData
}

type UserState struct {
	Step         int
	TaskListPage int
	TaskData     TaskData
	SearchQuery  string
	IsSearchMode bool
}

type StateStorage struct {
	mu     sync.RWMutex
	states map[int64]*UserState
}

func NewStateStorage() *StateStorage {
	return &StateStorage{
		states: make(map[int64]*UserState),
	}
}

func (s *StateStorage) Get(chatID int64) *UserState {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, exists := s.states[chatID]
	if !exists {
		// Если нет — создаём новое
		state = &UserState{
			Step:     0,
			TaskData: TaskData{},
		}
		s.states[chatID] = state
	}
	return state
}

func (s *StateStorage) Clear(chatID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.states, chatID)
}
