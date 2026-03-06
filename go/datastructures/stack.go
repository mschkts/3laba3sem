package datastructures

import (
	"encoding/json"
	"errors"
	"os"
)

type Stack struct {
	elements []string
}

func NewStack() *Stack {
	return &Stack{
		elements: make([]string, 0),
	}
}

func (s *Stack) Push(value string) {
	s.elements = append(s.elements, value)
}

func (s *Stack) Pop() {
	if len(s.elements) > 0 {
		s.elements = s.elements[:len(s.elements)-1]
	}
}

func (s *Stack) Top() (string, error) {
	if len(s.elements) == 0 {
		return "", errors.New("stack is empty")
	}
	return s.elements[len(s.elements)-1], nil
}

func (s *Stack) Size() int {
	return len(s.elements)
}

func (s *Stack) Serialize(filename string) error {
	data, err := json.Marshal(s.elements)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (s *Stack) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.elements)
}
