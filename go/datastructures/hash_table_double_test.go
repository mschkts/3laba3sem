package datastructures

import (
	"os"
	"testing"
)

func TestHashTableDouble(t *testing.T) {
	ht := NewHashTableDouble(16)
	ht.Insert("key1", "value1")
	ht.Insert("key2", "value2")

	val, ok := ht.Get("key1")
	if !ok || val != "value1" {
		t.Errorf("Expected value1, got %s", val)
	}

	ht.Remove("key1")
	_, ok = ht.Get("key1")
	if ok {
		t.Errorf("Expected key1 to be removed")
	}

	ht.Serialize("hash_double.json")

	ht2 := NewHashTableDouble(16)
	ht2.Deserialize("hash_double.json")
	if ht2.Size() != 1 {
		t.Errorf("Expected size 1, got %d", ht2.Size())
	}

	// Test updating existing key
	ht.Insert("key2", "value2_updated")
	val, ok = ht.Get("key2")
	if !ok || val != "value2_updated" {
		t.Errorf("Expected value2_updated, got %s", val)
	}

	// Test removing non-existent key
	ht.Remove("non_existent")

	// Test getting non-existent key
	_, ok = ht.Get("non_existent")
	if ok {
		t.Errorf("Expected not to find non_existent")
	}

	// Test resizing and collisions
	ht3 := NewHashTableDouble(4)
	for i := 0; i < 20; i++ {
		ht3.Insert(string(rune('A'+i)), "val")
	}
	if ht3.Size() != 20 {
		t.Errorf("Expected size 20, got %d", ht3.Size())
	}

	// Test serialization errors
	err := ht.Serialize("/invalid/path/hash_double.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = ht.Deserialize("/invalid/path/hash_double.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_hash_double.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = ht.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}

func TestHashTableDouble_EdgeCases(t *testing.T) {
	// Test initialization with invalid capacity
	ht := NewHashTableDouble(0)
	if ht.capacity != 16 {
		t.Errorf("Expected capacity 16, got %d", ht.capacity)
	}

	// Test inserting into a deleted slot
	ht.Insert("A", "1")
	ht.Remove("A")
	ht.Insert("A", "2")
	val, ok := ht.Get("A")
	if !ok || val != "2" {
		t.Errorf("Expected 2, got %v", val)
	}

	// Test removing a deleted element
	ht.Remove("A")
	ht.Remove("A") // Should not panic or change count incorrectly

	// Test getting a deleted element
	_, ok = ht.Get("A")
	if ok {
		t.Errorf("Expected not to find A")
	}
}

func BenchmarkHashTableDoubleInsert(b *testing.B) {
	ht := NewHashTableDouble(16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ht.Insert("key", "value")
	}
}
