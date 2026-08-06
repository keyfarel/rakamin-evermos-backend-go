package utils

import (
	"sync"
	"time"
)

type IdempotencyStatus string

const (
	StatusProcessing IdempotencyStatus = "PROCESSING"
	StatusCompleted  IdempotencyStatus = "COMPLETED"
)

type IdempotencyRecord struct {
	Status    IdempotencyStatus
	ExpiresAt time.Time
	Response  interface{}
}

// IdempotencyManager provides thread-safe in-memory idempotency locking.
type IdempotencyManager struct {
	mu      sync.RWMutex
	records map[string]*IdempotencyRecord
}

var (
	idempotencyOnce sync.Once
	idempotencyMgr  *IdempotencyManager
)

// GetIdempotencyManager returns a singleton instance of IdempotencyManager.
func GetIdempotencyManager() *IdempotencyManager {
	idempotencyOnce.Do(func() {
		idempotencyMgr = &IdempotencyManager{
			records: make(map[string]*IdempotencyRecord),
		}
		go idempotencyMgr.cleanup()
	})
	return idempotencyMgr
}

// TryLock attempts to set a key to PROCESSING if it doesn't exist or has expired.
func (m *IdempotencyManager) TryLock(key string, ttl time.Duration) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	record, exists := m.records[key]
	if exists && time.Now().Before(record.ExpiresAt) {
		return false
	}

	m.records[key] = &IdempotencyRecord{
		Status:    StatusProcessing,
		ExpiresAt: time.Now().Add(ttl),
	}
	return true
}

// Complete updates the record status to COMPLETED and sets a longer TTL.
func (m *IdempotencyManager) Complete(key string, response interface{}, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.records[key] = &IdempotencyRecord{
		Status:    StatusCompleted,
		ExpiresAt: time.Now().Add(ttl),
		Response:  response,
	}
}

// Unlock removes a key (e.g., if processing failed and we want to allow retry).
func (m *IdempotencyManager) Unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.records, key)
}

// GetRecord retrieves a record for a key.
func (m *IdempotencyManager) GetRecord(key string) (*IdempotencyRecord, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	record, exists := m.records[key]
	if exists && time.Now().After(record.ExpiresAt) {
		return nil, false
	}
	return record, exists
}

func (m *IdempotencyManager) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for key, record := range m.records {
			if now.After(record.ExpiresAt) {
				delete(m.records, key)
			}
		}
		m.mu.Unlock()
	}
}
