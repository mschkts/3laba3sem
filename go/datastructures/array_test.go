package datastructures

import (
	"testing"
)

func TestArray(t *testing.T) {
	arr := NewArray()
	arr.Push("A")
	arr.Push("B")

	if arr.Size() != 2 {
		t.Errorf("Expected size 2, got %d", arr.Size())
	}

	val, _ := arr.Get(0)
	if val != "A" {
		t.Errorf("Expected A, got %s", val)
	}

	err := arr.Serialize("array.json")
	if err != nil {
		t.Errorf("Serialization failed: %v", err)
	}

	arr2 := NewArray()
	err = arr2.Deserialize("array.json")
	if err != nil {
		t.Errorf("Deserialization failed: %v", err)
	}

	if arr2.Size() != 2 {
		t.Errorf("Expected size 2 after deserialization, got %d", arr2.Size())
	}
}

func TestArrayFullOperations(t *testing.T) {
	arr := NewArray()
	arr.Push("A")
	arr.Push("C")

	err := arr.InsertAt(1, "B")
	if err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}

	// Test out of bounds InsertAt
	err = arr.InsertAt(10, "X")
	if err == nil {
		t.Errorf("Expected error for out of bounds InsertAt")
	}
	err = arr.InsertAt(-1, "X")
	if err == nil {
		t.Errorf("Expected error for negative index InsertAt")
	}

	val, _ := arr.Get(1)
	if val != "B" {
		t.Errorf("Expected B, got %s", val)
	}

	// Test out of bounds Get
	_, err = arr.Get(10)
	if err == nil {
		t.Errorf("Expected error for out of bounds Get")
	}
	_, err = arr.Get(-1)
	if err == nil {
		t.Errorf("Expected error for negative index Get")
	}

	err = arr.Set(2, "D")
	if err != nil {
		t.Errorf("Set failed: %v", err)
	}

	// Test out of bounds Set
	err = arr.Set(10, "X")
	if err == nil {
		t.Errorf("Expected error for out of bounds Set")
	}
	err = arr.Set(-1, "X")
	if err == nil {
		t.Errorf("Expected error for negative index Set")
	}

	idx := arr.Search("B")
	if idx != 1 {
		t.Errorf("Expected index 1, got %d", idx)
	}

	idx = arr.Search("Z")
	if idx != -1 {
		t.Errorf("Expected index -1 for non-existent element, got %d", idx)
	}

	err = arr.RemoveAt(0)
	if err != nil {
		t.Errorf("RemoveAt failed: %v", err)
	}

	// Test out of bounds RemoveAt
	err = arr.RemoveAt(10)
	if err == nil {
		t.Errorf("Expected error for out of bounds RemoveAt")
	}
	err = arr.RemoveAt(-1)
	if err == nil {
		t.Errorf("Expected error for negative index RemoveAt")
	}

	val, _ = arr.Get(0)
	if val != "B" {
		t.Errorf("Expected B after removal, got %s", val)
	}

	val, err = arr.Pop()
	if err != nil || val != "D" {
		t.Errorf("Pop failed or returned wrong value: %s", val)
	}

	arr.Clear()
	if arr.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", arr.Size())
	}

	// Test Pop on empty array
	_, err = arr.Pop()
	if err == nil {
		t.Errorf("Expected error for Pop on empty array")
	}
}

func TestArrayCapacityGrowth(t *testing.T) {
	arr := NewArray()
	for i := 0; i < 20; i++ {
		arr.Push("test")
	}
	if arr.Size() != 20 {
		t.Errorf("Expected size 20, got %d", arr.Size())
	}
}

func TestArraySerializeErrors(t *testing.T) {
	arr := NewArray()
	err := arr.Serialize("/invalid/path/array.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = arr.Deserialize("/invalid/path/array.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test InsertAt at the end
	arr.Push("A")
	err = arr.InsertAt(1, "B")
	if err != nil {
		t.Errorf("InsertAt at end failed: %v", err)
	}
	if arr.Size() != 2 {
		t.Errorf("Expected size 2, got %d", arr.Size())
	}
}

func BenchmarkArrayPush(b *testing.B) {
	arr := NewArray()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.Push("test")
	}
}
