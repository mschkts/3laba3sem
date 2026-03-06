package datastructures

import (
	"os"
	"testing"
)

func TestBinaryTree(t *testing.T) {
	bt := NewBinaryTree()
	bt.Insert(10, "A")
	bt.Insert(5, "B")
	bt.Insert(15, "C")

	if bt.Size() != 3 {
		t.Errorf("Expected size 3, got %d", bt.Size())
	}

	val, ok := bt.Search(10)
	if !ok || val != "A" {
		t.Errorf("Expected A, got %s", val)
	}

	_, ok = bt.Search(20)
	if ok {
		t.Errorf("Expected not to find 20")
	}

	err := bt.Serialize("tree.json")
	if err != nil {
		t.Errorf("Serialization failed: %v", err)
	}

	bt2 := NewBinaryTree()
	err = bt2.Deserialize("tree.json")
	if err != nil {
		t.Errorf("Deserialization failed: %v", err)
	}

	if bt2.Size() != 3 {
		t.Errorf("Expected size 3 after deserialization, got %d", bt2.Size())
	}

	// Test updating existing key
	bt.Insert(10, "A_updated")
	val, ok = bt.Search(10)
	if !ok || val != "A_updated" {
		t.Errorf("Expected A_updated, got %s", val)
	}

	// Test searching in empty tree
	emptyBt := NewBinaryTree()
	_, ok = emptyBt.Search(10)
	if ok {
		t.Errorf("Expected not to find 10 in empty tree")
	}

	// Test serialization errors
	err = bt.Serialize("/invalid/path/tree.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = bt.Deserialize("/invalid/path/tree.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_tree.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = bt.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}
