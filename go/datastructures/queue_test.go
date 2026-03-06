package datastructures

import (
	"os"
	"testing"
)

func TestQueue(t *testing.T) {
	q := NewQueue()
	q.Push("A")
	q.Push("B")

	val, _ := q.Front()
	if val != "A" {
		t.Errorf("Expected A, got %s", val)
	}

	q.Pop()
	val, _ = q.Front()
	if val != "B" {
		t.Errorf("Expected B, got %s", val)
	}

	q.Serialize("queue.json")

	q2 := NewQueue()
	q2.Deserialize("queue.json")
	if q2.Size() != 1 {
		t.Errorf("Expected size 1, got %d", q2.Size())
	}

	// Test Pop on empty queue
	q2.Pop() // Now empty
	q2.Pop() // Should not panic

	// Test Front on empty queue
	_, err := q2.Front()
	if err == nil {
		t.Errorf("Expected error when getting front of empty queue")
	}

	// Test serialization errors
	err = q.Serialize("/invalid/path/queue.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = q.Deserialize("/invalid/path/queue.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_queue.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = q.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}
