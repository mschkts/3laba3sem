package datastructures

import (
	"encoding/json"
	"os"
)

// Set implementation using a map to achieve O(1) average time complexity
// for add, remove, and check operations.
type Set struct {
	data map[string]struct{}
}

func NewSet() *Set {
	return &Set{
		data: make(map[string]struct{}),
	}
}

// SETADD adds an element to the set
func (s *Set) SETADD(value string) {
	s.data[value] = struct{}{}
}

// SETDEL removes an element from the set
func (s *Set) SETDEL(value string) {
	delete(s.data, value)
}

// SET_AT checks if an element is in the set
func (s *Set) SET_AT(value string) bool {
	_, exists := s.data[value]
	return exists
}

func (s *Set) Size() int {
	return len(s.data)
}

func (s *Set) Serialize(filename string) error {
	// Convert map keys to a slice for serialization
	elements := make([]string, 0, len(s.data))
	for k := range s.data {
		elements = append(elements, k)
	}

	data, err := json.Marshal(elements)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (s *Set) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	var elements []string
	err = json.Unmarshal(data, &elements)
	if err != nil {
		return err
	}

	// Rebuild the map
	s.data = make(map[string]struct{})
	for _, v := range elements {
		s.SETADD(v)
	}

	return nil
}
