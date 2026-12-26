package storage

import (
	"strconv"
	"sync"
)

type Link struct {
	ID          string
	OriginalURL string
}

type Memory struct {
	mu      sync.RWMutex
	urls    map[string]string
	history map[string][]Link
}

func New() *Memory {
	return &Memory{urls: make(map[string]string), history: make(map[string][]Link)}
}

func (m *Memory) Save(userID, original string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Записи не удаляются, поэтому размер карты служит счётчиком.
	id := strconv.FormatInt(int64(len(m.urls))+1, 36)
	m.urls[id] = original
	m.history[userID] = append(m.history[userID], Link{ID: id, OriginalURL: original})
	return id
}

func (m *Memory) Lookup(id string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	original, ok := m.urls[id]
	return original, ok
}

func (m *Memory) History(userID string) []Link {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]Link(nil), m.history[userID]...)
}
