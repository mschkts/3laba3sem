package datastructures

import (
	"encoding/json"
	"os"
)

type CuckooEntry struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	IsOccupied bool   `json:"is_occupied"`
}

type HashTableCuckoo struct {
	table1   []CuckooEntry
	table2   []CuckooEntry
	capacity int
	count    int
}

func NewHashTableCuckoo(initialCapacity int) *HashTableCuckoo {
	if initialCapacity <= 0 {
		initialCapacity = 16
	}
	return &HashTableCuckoo{
		table1:   make([]CuckooEntry, initialCapacity),
		table2:   make([]CuckooEntry, initialCapacity),
		capacity: initialCapacity,
		count:    0,
	}
}

func (h *HashTableCuckoo) hash1(key string) int {
	var hash uint32 = 5381
	for i := 0; i < len(key); i++ {
		hash = ((hash << 5) + hash) + uint32(key[i])
	}
	return int(hash % uint32(h.capacity))
}

func (h *HashTableCuckoo) hash2(key string) int {
	var hash uint32 = 0
	for i := 0; i < len(key); i++ {
		hash = uint32(key[i]) + (hash << 6) + (hash << 16) - hash
	}
	return int(hash % uint32(h.capacity))
}

func (h *HashTableCuckoo) rehash() {
	oldTable1 := h.table1
	oldTable2 := h.table2

	h.capacity *= 2
	h.table1 = make([]CuckooEntry, h.capacity)
	h.table2 = make([]CuckooEntry, h.capacity)
	h.count = 0

	for _, entry := range oldTable1 {
		if entry.IsOccupied {
			h.Insert(entry.Key, entry.Value)
		}
	}
	for _, entry := range oldTable2 {
		if entry.IsOccupied {
			h.Insert(entry.Key, entry.Value)
		}
	}
}

func (h *HashTableCuckoo) Insert(key, value string) {
	// Check if already exists
	idx1 := h.hash1(key)
	if h.table1[idx1].IsOccupied && h.table1[idx1].Key == key {
		h.table1[idx1].Value = value
		return
	}
	idx2 := h.hash2(key)
	if h.table2[idx2].IsOccupied && h.table2[idx2].Key == key {
		h.table2[idx2].Value = value
		return
	}

	if h.count >= h.capacity {
		h.rehash()
	}

	currKey := key
	currVal := value
	maxLoop := 50

	for i := 0; i < maxLoop; i++ {
		idx1 = h.hash1(currKey)
		if !h.table1[idx1].IsOccupied {
			h.table1[idx1] = CuckooEntry{Key: currKey, Value: currVal, IsOccupied: true}
			h.count++
			return
		}

		// Evict from table1
		currKey, h.table1[idx1].Key = h.table1[idx1].Key, currKey
		currVal, h.table1[idx1].Value = h.table1[idx1].Value, currVal

		idx2 = h.hash2(currKey)
		if !h.table2[idx2].IsOccupied {
			h.table2[idx2] = CuckooEntry{Key: currKey, Value: currVal, IsOccupied: true}
			h.count++
			return
		}

		// Evict from table2
		currKey, h.table2[idx2].Key = h.table2[idx2].Key, currKey
		currVal, h.table2[idx2].Value = h.table2[idx2].Value, currVal
	}

	// Cycle detected
	h.rehash()
	h.Insert(currKey, currVal)
}

func (h *HashTableCuckoo) Get(key string) (string, bool) {
	idx1 := h.hash1(key)
	if h.table1[idx1].IsOccupied && h.table1[idx1].Key == key {
		return h.table1[idx1].Value, true
	}

	idx2 := h.hash2(key)
	if h.table2[idx2].IsOccupied && h.table2[idx2].Key == key {
		return h.table2[idx2].Value, true
	}

	return "", false
}

func (h *HashTableCuckoo) Remove(key string) {
	idx1 := h.hash1(key)
	if h.table1[idx1].IsOccupied && h.table1[idx1].Key == key {
		h.table1[idx1].IsOccupied = false
		h.count--
		return
	}

	idx2 := h.hash2(key)
	if h.table2[idx2].IsOccupied && h.table2[idx2].Key == key {
		h.table2[idx2].IsOccupied = false
		h.count--
		return
	}
}

func (h *HashTableCuckoo) Size() int {
	return h.count
}

func (h *HashTableCuckoo) Serialize(filename string) error {
	entries := make([]CuckooEntry, 0, h.count)
	for _, entry := range h.table1 {
		if entry.IsOccupied {
			entries = append(entries, entry)
		}
	}
	for _, entry := range h.table2 {
		if entry.IsOccupied {
			entries = append(entries, entry)
		}
	}

	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (h *HashTableCuckoo) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	var entries []CuckooEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}

	h.capacity = len(entries) * 2
	if h.capacity < 16 {
		h.capacity = 16
	}
	h.table1 = make([]CuckooEntry, h.capacity)
	h.table2 = make([]CuckooEntry, h.capacity)
	h.count = 0

	for _, entry := range entries {
		h.Insert(entry.Key, entry.Value)
	}
	return nil
}
