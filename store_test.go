package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestSetAndGet(t *testing.T) {
	s := NewStore()
	s.Set("name", "Aman")

	v, ok := s.Get("name")
	if !ok || v != "Aman" {
		t.Fatalf("expected Aman, got %q (found=%v)", v, ok)
	}
}

func TestGetMissing(t *testing.T) {
	s := NewStore()
	if _, ok := s.Get("nothing"); ok {
		t.Fatal("expected the key to be missing")
	}
}

func TestDel(t *testing.T) {
	s := NewStore()
	s.Set("a", "1")
	s.Set("b", "2")

	removed := s.Del("a", "missing")
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}
	if _, ok := s.Get("a"); ok {
		t.Fatal("a should be gone")
	}
	if _, ok := s.Get("b"); !ok {
		t.Fatal("b should still exist")
	}
}


func TestConcurrentWrites(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup 

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			s.Set(fmt.Sprintf("key%d", n), "value")
		}(i)
	}
	wg.Wait() 

	for i := 0; i < 100; i++ {
		if _, ok := s.Get(fmt.Sprintf("key%d", i)); !ok {
			t.Fatalf("key%d is missing", i)
		}
	}
}