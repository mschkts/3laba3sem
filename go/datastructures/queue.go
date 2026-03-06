package datastructures

import (
	"encoding/json"
	"errors"
	"os"
)

type Queue struct {
	elements []string
}

func NewQueue() *Queue {
	return &Queue{
		elements: make([]string, 0),
	}
}

func (q *Queue) Push(value string) {
	q.elements = append(q.elements, value)
}

func (q *Queue) Pop() {
	if len(q.elements) > 0 {
		q.elements = q.elements[1:]
	}
}

func (q *Queue) Front() (string, error) {
	if len(q.elements) == 0 {
		return "", errors.New("queue is empty")
	}
	return q.elements[0], nil
}

func (q *Queue) Size() int {
	return len(q.elements)
}

func (q *Queue) Serialize(filename string) error {
	data, err := json.Marshal(q.elements)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (q *Queue) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &q.elements)
}
