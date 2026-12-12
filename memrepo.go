package main

import (
	"context"
	"sync"
)

type MemRepo struct {
	mu sync.Mutex
	saved map[string]int
}

func NewMemRepo() *MemRepo {
	return &MemRepo{saved: make(map[string]int)}
}

func (m *MemRepo) Save(ctx context.Context, id string, amount int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.saved[id] = amount
	return nil
}