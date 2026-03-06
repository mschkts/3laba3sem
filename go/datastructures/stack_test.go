package datastructures

import (
	"os"
	"testing"
)

func TestStack(t *testing.T) {
	s := NewStack()
	s.Push("A")
	s.Push("B")

	val, _ := s.Top()
	if val != "B" {
		t.Errorf("Expected B, got %s", val)
	}

	s.Pop()
	val, _ = s.Top()
	if val != "A" {
		t.Errorf("Expected A, got %s", val)
	}

	s.Serialize("stack.json")

	s2 := NewStack()
	s2.Deserialize("stack.json")
	if s2.Size() != 1 {
		t.Errorf("Expected size 1, got %d", s2.Size())
	}

	// Test Pop on empty stack
	s2.Pop() // Now empty
	s2.Pop() // Should not panic

	// Test Top on empty stack
	_, err := s2.Top()
	if err == nil {
		t.Errorf("Expected error when getting top of empty stack")
	}

	// Test serialization errors
	err = s.Serialize("/invalid/path/stack.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = s.Deserialize("/invalid/path/stack.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_stack.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = s.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}
