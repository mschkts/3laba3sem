package datastructures

import (
	"os"
	"testing"
)

func TestSet(t *testing.T) {
	s := NewSet()

	// Test SETADD
	s.SETADD("A")
	s.SETADD("B")
	s.SETADD("A") // Duplicate should not increase size

	if s.Size() != 2 {
		t.Errorf("Expected size 2, got %d", s.Size())
	}

	// Test SET_AT
	if !s.SET_AT("A") {
		t.Errorf("Expected A to be in set")
	}
	if !s.SET_AT("B") {
		t.Errorf("Expected B to be in set")
	}
	if s.SET_AT("C") {
		t.Errorf("Expected C not to be in set")
	}

	// Test SETDEL
	s.SETDEL("A")
	if s.Size() != 1 {
		t.Errorf("Expected size 1 after deletion, got %d", s.Size())
	}
	if s.SET_AT("A") {
		t.Errorf("Expected A to be deleted")
	}

	// Test Serialization
	s.SETADD("C")
	err := s.Serialize("set.json")
	if err != nil {
		t.Errorf("Serialization failed: %v", err)
	}

	s2 := NewSet()
	err = s2.Deserialize("set.json")
	if err != nil {
		t.Errorf("Deserialization failed: %v", err)
	}

	if s2.Size() != 2 {
		t.Errorf("Expected size 2 after deserialization, got %d", s2.Size())
	}
	if !s2.SET_AT("B") || !s2.SET_AT("C") {
		t.Errorf("Deserialized set missing elements")
	}

	// Test serialization errors
	err = s.Serialize("/invalid/path/set.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = s.Deserialize("/invalid/path/set.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_set.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = s.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}

func BenchmarkSetAdd(b *testing.B) {
	s := NewSet()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.SETADD("test")
	}
}
