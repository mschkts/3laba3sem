package datastructures

import (
	"os"
	"testing"
)

func TestHashTableCuckoo_InsertAndGet(t *testing.T) {
	ht := NewHashTableCuckoo(16)
	ht.Insert("key1", "value1")
	ht.Insert("key2", "value2")

	val, ok := ht.Get("key1")
	if !ok || val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	val, ok = ht.Get("key2")
	if !ok || val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}

	_, ok = ht.Get("key3")
	if ok {
		t.Errorf("Expected key3 to not exist")
	}
}

func TestHashTableCuckoo_Update(t *testing.T) {
	ht := NewHashTableCuckoo(16)
	ht.Insert("key1", "value1")
	ht.Insert("key1", "value2")

	val, ok := ht.Get("key1")
	if !ok || val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}
	if ht.Size() != 1 {
		t.Errorf("Expected size 1, got %d", ht.Size())
	}
}

func TestHashTableCuckoo_Remove(t *testing.T) {
	ht := NewHashTableCuckoo(16)
	ht.Insert("key1", "value1")
	ht.Remove("key1")

	_, ok := ht.Get("key1")
	if ok {
		t.Errorf("Expected key1 to be removed")
	}
	if ht.Size() != 0 {
		t.Errorf("Expected size 0, got %d", ht.Size())
	}
}

func TestHashTableCuckoo_RehashAndCycle(t *testing.T) {
	ht := NewHashTableCuckoo(4)
	// Insert enough elements to trigger rehashing and potential cycles
	for i := 0; i < 20; i++ {
		ht.Insert(string(rune('A'+i)), "val")
	}

	if ht.Size() != 20 {
		t.Errorf("Expected size 20, got %d", ht.Size())
	}

	for i := 0; i < 20; i++ {
		val, ok := ht.Get(string(rune('A' + i)))
		if !ok || val != "val" {
			t.Errorf("Expected to find key %c", 'A'+i)
		}
	}
}

func TestHashTableCuckoo_SerializeDeserialize(t *testing.T) {
	ht := NewHashTableCuckoo(16)
	ht.Insert("key1", "value1")
	ht.Insert("key2", "value2")

	filename := "test_cuckoo.json"
	defer os.Remove(filename)

	err := ht.Serialize(filename)
	if err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}

	ht2 := NewHashTableCuckoo(16)
	err = ht2.Deserialize(filename)
	if err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}

	val, ok := ht2.Get("key1")
	if !ok || val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	val, ok = ht2.Get("key2")
	if !ok || val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}

	// Test serialization errors
	err = ht.Serialize("/invalid/path/cuckoo.json")
	if err == nil {
		t.Errorf("Expected error for invalid serialize path")
	}

	err = ht.Deserialize("/invalid/path/cuckoo.json")
	if err == nil {
		t.Errorf("Expected error for invalid deserialize path")
	}

	// Test invalid JSON deserialization
	invalidJsonFile := "invalid_cuckoo.json"
	os.WriteFile(invalidJsonFile, []byte("invalid json"), 0644)
	defer os.Remove(invalidJsonFile)
	err = ht.Deserialize(invalidJsonFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON deserialization")
	}
}

func TestHashTableCuckoo_EdgeCases(t *testing.T) {
	// Test initialization with invalid capacity
	ht := NewHashTableCuckoo(0)
	if ht.capacity != 16 {
		t.Errorf("Expected capacity 16, got %d", ht.capacity)
	}

	// Test removing non-existent key
	ht.Remove("non_existent")

	// Test updating key in table2
	// This is tricky to force deterministically without knowing the exact hash values,
	// but inserting many elements and updating them all covers it.
	for i := 0; i < 50; i++ {
		ht.Insert(string(rune('A'+i)), "val1")
	}
	for i := 0; i < 50; i++ {
		ht.Insert(string(rune('A'+i)), "val2")
	}
	for i := 0; i < 50; i++ {
		val, ok := ht.Get(string(rune('A' + i)))
		if !ok || val != "val2" {
			t.Errorf("Expected val2, got %v", val)
		}
	}

	// Test removing from table2
	for i := 0; i < 50; i++ {
		ht.Remove(string(rune('A' + i)))
	}
	if ht.Size() != 0 {
		t.Errorf("Expected size 0, got %d", ht.Size())
	}

	// Test updating key in table2
	ht2 := NewHashTableCuckoo(4)
	// Force elements into table2 by causing collisions in table1
	ht2.Insert("A", "1")
	ht2.Insert("B", "2")
	ht2.Insert("C", "3")
	ht2.Insert("D", "4")
	ht2.Insert("E", "5")

	// Update an element that is likely in table2
	ht2.Insert("A", "1_updated")
	val, ok := ht2.Get("A")
	if !ok || val != "1_updated" {
		t.Errorf("Expected 1_updated, got %v", val)
	}

	// Force a cycle to test the cycle detection logic
	// This is hard to do deterministically, but we can try to insert many elements with the same hash
	// In our simple hash functions, similar strings might collide
	ht3 := NewHashTableCuckoo(4)
	for i := 0; i < 100; i++ {
		ht3.Insert(string(rune('A'+i%10))+string(rune('B'+i/10)), "val")
	}
}
