package datastructures

import (
	"encoding/json"
	"os"
)

type HashTable struct {
	data map[string]string
}

func NewHashTable() *HashTable {
	return &HashTable{
		data: make(map[string]string),
	}
}

func (h *HashTable) Insert(key, value string) {
	h.data[key] = value
}

func (h *HashTable) Get(key string) (string, bool) {
	val, ok := h.data[key]
	return val, ok
}

func (h *HashTable) Remove(key string) {
	delete(h.data, key)
}

func (h *HashTable) Size() int {
	return len(h.data)
}

func (h *HashTable) Serialize(filename string) error {
	data, err := json.Marshal(h.data)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (h *HashTable) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &h.data)
}
