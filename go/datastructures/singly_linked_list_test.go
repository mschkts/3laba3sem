package datastructures

import (
	"os"
	"testing"
)

func TestSinglyLinkedList(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")

	if list.Size() != 2 {
		t.Errorf("Expected size 2, got %d", list.Size())
	}

	if !list.Search("A") {
		t.Errorf("Expected to find A")
	}

	err := list.Serialize("slist.json")
	if err != nil {
		t.Errorf("Serialization failed: %v", err)
	}

	list2 := NewSinglyLinkedList()
	err = list2.Deserialize("slist.json")
	if err != nil {
		t.Errorf("Deserialization failed: %v", err)
	}

	if list2.Size() != 2 {
		t.Errorf("Expected size 2 after deserialization, got %d", list2.Size())
	}

	// Test Search for non-existent element
	if list.Search("C") {
		t.Errorf("Expected not to find C")
	}

	// Test serialization errors
	err = list.Serialize("/invalid/path/slist.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = list.Deserialize("/invalid/path/slist.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_slist.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = list.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}
