package datastructures

import (
	"encoding/json"
	"os"
)

type TreeNode struct {
	Key   int       `json:"key"`
	Value string    `json:"value"`
	Left  *TreeNode `json:"left"`
	Right *TreeNode `json:"right"`
}

type BinaryTree struct {
	Root  *TreeNode `json:"root"`
	count int
}

func NewBinaryTree() *BinaryTree {
	return &BinaryTree{}
}

func (t *BinaryTree) Insert(key int, value string) {
	t.Root = t.insertRecursive(t.Root, key, value)
}

func (t *BinaryTree) insertRecursive(node *TreeNode, key int, value string) *TreeNode {
	if node == nil {
		t.count++
		return &TreeNode{Key: key, Value: value}
	}
	if key < node.Key {
		node.Left = t.insertRecursive(node.Left, key, value)
	} else if key > node.Key {
		node.Right = t.insertRecursive(node.Right, key, value)
	} else {
		node.Value = value
	}
	return node
}

func (t *BinaryTree) Search(key int) (string, bool) {
	node := t.searchRecursive(t.Root, key)
	if node == nil {
		return "", false
	}
	return node.Value, true
}

func (t *BinaryTree) searchRecursive(node *TreeNode, key int) *TreeNode {
	if node == nil || node.Key == key {
		return node
	}
	if key < node.Key {
		return t.searchRecursive(node.Left, key)
	}
	return t.searchRecursive(node.Right, key)
}

func (t *BinaryTree) Size() int {
	return t.count
}

func (t *BinaryTree) Serialize(filename string) error {
	data, err := json.Marshal(t.Root)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (t *BinaryTree) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &t.Root)
	if err != nil {
		return err
	}

	// Recalculate count
	t.count = t.countNodes(t.Root)
	return nil
}

func (t *BinaryTree) countNodes(node *TreeNode) int {
	if node == nil {
		return 0
	}
	return 1 + t.countNodes(node.Left) + t.countNodes(node.Right)
}
