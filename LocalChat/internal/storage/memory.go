package storage

import (
	"errors"
	"localchat/internal/models"
	"sync"
)

type MemoryStroage struct {
	messages []models.Message
	mu       sync.RWMutex
}

func NewMemoryStorage() *MemoryStroage {
	return &MemoryStroage{
		messages: make([]models.Message, 0),
	}
}

func (m *MemoryStroage) AddMessage(message models.Message) error {
	if message.Text == "" {
		return errors.New("Текст не может быть пустым")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, message)
	return nil
}

func (m *MemoryStroage) GetMessage() []models.Message {
	m.mu.RLock()

	defer m.mu.RUnlock()

	result := make([]models.Message, len(m.messages))

	copy(result, m.messages)

	return result
}
