package datastructures

import (
	"encoding/json"
	"os"
)

type SNode struct {
	Data string `json:"data"`
	Next *SNode `json:"next"`
}

type SinglyLinkedList struct {
	Head  *SNode `json:"head"`
	count int
}

func NewSinglyLinkedList() *SinglyLinkedList {
	return &SinglyLinkedList{}
}

func (l *SinglyLinkedList) PushBack(value string) {
	newNode := &SNode{Data: value}
	if l.Head == nil {
		l.Head = newNode
	} else {
		current := l.Head
		for current.Next != nil {
			current = current.Next
		}
		current.Next = newNode
	}
	l.count++
}

func (l *SinglyLinkedList) Search(value string) bool {
	current := l.Head
	for current != nil {
		if current.Data == value {
			return true
		}
		current = current.Next
	}
	return false
}

func (l *SinglyLinkedList) Size() int {
	return l.count
}

func (l *SinglyLinkedList) Serialize(filename string) error {
	data, err := json.Marshal(l.Head)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (l *SinglyLinkedList) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &l.Head)
	if err != nil {
		return err
	}

	// Recalculate count
	l.count = 0
	current := l.Head
	for current != nil {
		l.count++
		current = current.Next
	}
	return nil
}
