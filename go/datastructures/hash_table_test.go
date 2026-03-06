package datastructures

import (
	"os"
	"testing"
)

func TestHashTable(t *testing.T) {
	ht := NewHashTable()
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

	ht.Serialize("hash.json")

	ht2 := NewHashTable()
	ht2.Deserialize("hash.json")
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

	// Test serialization errors
	err := ht.Serialize("/invalid/path/hash.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_hash.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = ht.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}

func BenchmarkHashTableInsert(b *testing.B) {
	ht := NewHashTable()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ht.Insert("key", "value")
	}
}
