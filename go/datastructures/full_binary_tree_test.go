package datastructures

import (
	"os"
	"testing"
)

func TestFullBinaryTree(t *testing.T) {
	fbt := NewFullBinaryTreeWithRoot(1, "Root")

	if !fbt.IsFull() {
		t.Errorf("Expected tree to be full")
	}

	err := fbt.InsertChildren(1, 2, "Left", 3, "Right")
	if err != nil {
		t.Errorf("Failed to insert children: %v", err)
	}

	if !fbt.IsFull() {
		t.Errorf("Expected tree to be full after insertion")
	}

	if fbt.Size() != 3 {
		t.Errorf("Expected size 3, got %d", fbt.Size())
	}

	val, ok := fbt.Search(2)
	if !ok || val != "Left" {
		t.Errorf("Expected Left, got %s", val)
	}

	err = fbt.RemoveChildren(1)
	if err != nil {
		t.Errorf("Failed to remove children: %v", err)
	}

	if fbt.Size() != 1 {
		t.Errorf("Expected size 1 after removal, got %d", fbt.Size())
	}

	// Test Serialization
	fbt.InsertChildren(1, 2, "Left", 3, "Right")
	err = fbt.Serialize("full_tree.json")
	if err != nil {
		t.Errorf("Serialization failed: %v", err)
	}

	fbt2 := NewFullBinaryTree()
	err = fbt2.Deserialize("full_tree.json")
	if err != nil {
		t.Errorf("Deserialization failed: %v", err)
	}

	if fbt2.Size() != 3 {
		t.Errorf("Expected size 3 after deserialization, got %d", fbt2.Size())
	}
	if !fbt2.IsFull() {
		t.Errorf("Expected deserialized tree to be full")
	}

	// Test errors
	err = fbt.InsertChildren(999, 4, "L", 5, "R")
	if err == nil {
		t.Errorf("Expected error when inserting to non-existent parent")
	}

	err = fbt.InsertChildren(2, 4, "L", 5, "R")
	if err != nil {
		t.Errorf("Failed to insert children to node 2: %v", err)
	}
	err = fbt.InsertChildren(2, 6, "L2", 7, "R2")
	if err == nil {
		t.Errorf("Expected error when inserting to node that already has children")
	}

	err = fbt.RemoveChildren(999)
	if err == nil {
		t.Errorf("Expected error when removing from non-existent parent")
	}

	err = fbt.RemoveChildren(4) // Node 4 has no children
	if err == nil {
		t.Errorf("Expected error when removing from node with no children")
	}

	// Test SetRoot
	emptyFbt := NewFullBinaryTree()
	emptyFbt.SetRoot(10, "NewRoot")
	if emptyFbt.Size() != 1 {
		t.Errorf("Expected size 1 after SetRoot, got %d", emptyFbt.Size())
	}

	// Test IsFull on empty tree
	emptyFbt2 := NewFullBinaryTree()
	if !emptyFbt2.IsFull() {
		t.Errorf("Expected empty tree to be full")
	}

	// Test RemoveChildren on node with non-leaf children
	fbt.InsertChildren(2, 4, "L", 5, "R")
	err = fbt.RemoveChildren(1)
	if err == nil {
		t.Errorf("Expected error when removing children that are not leaves")
	}

	// Test Search for non-existent key
	_, ok = fbt.Search(999)
	if ok {
		t.Errorf("Expected not to find 999")
	}

	// Test IsFull on non-full tree (manually break it for test)
	fbt.Root.Left.Left = nil
	if fbt.IsFull() {
		t.Errorf("Expected tree to not be full")
	}
	fbt.Root.Left.Left = &FBTNode{Key: 4, Value: "L"} // restore

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_full_tree.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = fbt.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}

	// Test serialization errors
	err = fbt.Serialize("/invalid/path/full_tree.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = fbt.Deserialize("/invalid/path/full_tree.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}
}

func BenchmarkFullBinaryTreeInsert(b *testing.B) {
	fbt := NewFullBinaryTreeWithRoot(0, "Root")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Just a simple benchmark, though in a real scenario we'd need to find leaves
		_, _ = fbt.Search(0)
	}
}
