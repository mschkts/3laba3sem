package datastructures

import (
	"testing"
)

func TestLRUCache(t *testing.T) {
	cache := NewLRUCache(2)
	cache.Put("1", "A")
	cache.Put("2", "B")

	val, err := cache.Get("1")
	if err != nil || val != "A" {
		t.Errorf("Expected A, got %s", val)
	}

	cache.Put("3", "C") // Evicts key "2"

	_, err = cache.Get("2")
	if err == nil {
		t.Errorf("Expected key 2 to be evicted")
	}

	val, err = cache.Get("3")
	if err != nil || val != "C" {
		t.Errorf("Expected C, got %s", val)
	}

	// Test updating existing key
	cache.Put("1", "A_updated")
	val, err = cache.Get("1")
	if err != nil || val != "A_updated" {
		t.Errorf("Expected A_updated, got %s", val)
	}

	// Test Size
	if cache.Size() != 2 {
		t.Errorf("Expected size 2, got %d", cache.Size())
	}
}

func BenchmarkLRUCachePut(b *testing.B) {
	cache := NewLRUCache(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Put("key", "value")
	}
}
