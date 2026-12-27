package main

import "sync"

type Store struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewStore() *Store {
	return &Store{data: make(map[string]string)}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()          
	defer s.mu.RUnlock() 
	v, ok := s.data[key]
	return v, ok
}


func (s *Store) Set(key, value string) {
	s.mu.Lock()         // only one writer at a time
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	removed := 0
	for _, k := range keys {
		if _, ok := s.data[k]; ok {
			delete(s.data, k)
			removed++
		}
	}
	return removed
}