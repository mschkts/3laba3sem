package datastructures

import (
	"encoding/json"
	"os"
)

type DoubleHashEntry struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	IsOccupied bool   `json:"is_occupied"`
	IsDeleted  bool   `json:"is_deleted"`
}

type HashTableDouble struct {
	table    []DoubleHashEntry
	capacity int
	count    int
}

func NewHashTableDouble(initialCapacity int) *HashTableDouble {
	if initialCapacity <= 0 {
		initialCapacity = 16
	}
	return &HashTableDouble{
		table:    make([]DoubleHashEntry, initialCapacity),
		capacity: initialCapacity,
		count:    0,
	}
}

func (h *HashTableDouble) hash1(key string) int {
	var hash uint32 = 5381
	for i := 0; i < len(key); i++ {
		hash = ((hash << 5) + hash) + uint32(key[i])
	}
	return int(hash % uint32(h.capacity))
}

func (h *HashTableDouble) hash2(key string) int {
	var hash uint32 = 0
	for i := 0; i < len(key); i++ {
		hash = uint32(key[i]) + (hash << 6) + (hash << 16) - hash
	}
	step := int(hash % uint32(h.capacity))
	if step%2 == 0 {
		step++
	}
	return step
}

func (h *HashTableDouble) resize() {
	oldTable := h.table
	h.capacity *= 2
	h.table = make([]DoubleHashEntry, h.capacity)
	h.count = 0

	for _, entry := range oldTable {
		if entry.IsOccupied && !entry.IsDeleted {
			h.Insert(entry.Key, entry.Value)
		}
	}
}

func (h *HashTableDouble) Insert(key, value string) {
	if float64(h.count) >= float64(h.capacity)*0.7 {
		h.resize()
	}

	index := h.hash1(key)
	step := h.hash2(key)
	firstDeleted := -1

	for i := 0; i < h.capacity; i++ {
		if !h.table[index].IsOccupied {
			if firstDeleted != -1 {
				index = firstDeleted
			}
			h.table[index] = DoubleHashEntry{Key: key, Value: value, IsOccupied: true, IsDeleted: false}
			h.count++
			return
		}
		if h.table[index].Key == key && !h.table[index].IsDeleted {
			h.table[index].Value = value
			return
		}
		if h.table[index].IsDeleted && firstDeleted == -1 {
			firstDeleted = index
		}
		index = (index + step) % h.capacity
	}
}

func (h *HashTableDouble) Get(key string) (string, bool) {
	index := h.hash1(key)
	step := h.hash2(key)

	for i := 0; i < h.capacity; i++ {
		if !h.table[index].IsOccupied {
			break
		}
		if h.table[index].Key == key && !h.table[index].IsDeleted {
			return h.table[index].Value, true
		}
		index = (index + step) % h.capacity
	}
	return "", false
}

func (h *HashTableDouble) Remove(key string) {
	index := h.hash1(key)
	step := h.hash2(key)

	for i := 0; i < h.capacity; i++ {
		if !h.table[index].IsOccupied {
			return
		}
		if h.table[index].Key == key && !h.table[index].IsDeleted {
			h.table[index].IsDeleted = true
			h.count--
			return
		}
		index = (index + step) % h.capacity
	}
}

func (h *HashTableDouble) Size() int {
	return h.count
}

func (h *HashTableDouble) Serialize(filename string) error {
	entries := make([]DoubleHashEntry, 0, h.count)
	for _, entry := range h.table {
		if entry.IsOccupied && !entry.IsDeleted {
			entries = append(entries, entry)
		}
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (h *HashTableDouble) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	var entries []DoubleHashEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}

	h.capacity = len(entries) * 2
	if h.capacity < 16 {
		h.capacity = 16
	}
	h.table = make([]DoubleHashEntry, h.capacity)
	h.count = 0

	for _, entry := range entries {
		h.Insert(entry.Key, entry.Value)
	}
	return nil
}
