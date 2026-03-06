package datastructures

import (
	"encoding/json"
	"errors"
	"os"
)

type Array struct {
	elements []string
}

func NewArray() *Array {
	return &Array{
		elements: make([]string, 0),
	}
}

func (a *Array) Push(value string) {
	a.elements = append(a.elements, value)
}

func (a *Array) Pop() (string, error) {
	if len(a.elements) == 0 {
		return "", errors.New("array is empty")
	}
	val := a.elements[len(a.elements)-1]
	a.elements = a.elements[:len(a.elements)-1]
	return val, nil
}

func (a *Array) InsertAt(index int, value string) error {
	if index < 0 || index > len(a.elements) {
		return errors.New("index out of bounds")
	}
	if index == len(a.elements) {
		a.elements = append(a.elements, value)
		return nil
	}
	a.elements = append(a.elements[:index+1], a.elements[index:]...)
	a.elements[index] = value
	return nil
}

func (a *Array) RemoveAt(index int) error {
	if index < 0 || index >= len(a.elements) {
		return errors.New("index out of bounds")
	}
	a.elements = append(a.elements[:index], a.elements[index+1:]...)
	return nil
}

func (a *Array) Set(index int, value string) error {
	if index < 0 || index >= len(a.elements) {
		return errors.New("index out of bounds")
	}
	a.elements[index] = value
	return nil
}

func (a *Array) Search(value string) int {
	for i, v := range a.elements {
		if v == value {
			return i
		}
	}
	return -1
}

func (a *Array) Get(index int) (string, error) {
	if index < 0 || index >= len(a.elements) {
		return "", errors.New("index out of bounds")
	}
	return a.elements[index], nil
}

func (a *Array) Size() int {
	return len(a.elements)
}

func (a *Array) Clear() {
	a.elements = make([]string, 0)
}

func (a *Array) Serialize(filename string) error {
	data, err := json.Marshal(a.elements)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (a *Array) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.elements)
}
