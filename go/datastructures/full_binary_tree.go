package datastructures

import (
	"encoding/json"
	"errors"
	"os"
)

type FBTNode struct {
	Key   int      `json:"key"`
	Value string   `json:"value"`
	Left  *FBTNode `json:"left"`
	Right *FBTNode `json:"right"`
}

type FullBinaryTree struct {
	Root  *FBTNode `json:"root"`
	count int
}

func NewFullBinaryTree() *FullBinaryTree {
	return &FullBinaryTree{}
}

func NewFullBinaryTreeWithRoot(key int, value string) *FullBinaryTree {
	return &FullBinaryTree{
		Root:  &FBTNode{Key: key, Value: value},
		count: 1,
	}
}

func (t *FullBinaryTree) SetRoot(key int, value string) {
	t.Root = &FBTNode{Key: key, Value: value}
	t.count = 1
}

func (t *FullBinaryTree) searchRecursive(node *FBTNode, key int) *FBTNode {
	if node == nil {
		return nil
	}
	if node.Key == key {
		return node
	}
	leftResult := t.searchRecursive(node.Left, key)
	if leftResult != nil {
		return leftResult
	}
	return t.searchRecursive(node.Right, key)
}

func (t *FullBinaryTree) InsertChildren(parentKey int, leftKey int, leftVal string, rightKey int, rightVal string) error {
	parent := t.searchRecursive(t.Root, parentKey)
	if parent == nil {
		return errors.New("parent key not found")
	}
	if parent.Left != nil || parent.Right != nil {
		return errors.New("parent already has children. Can only add to a leaf node")
	}

	parent.Left = &FBTNode{Key: leftKey, Value: leftVal}
	parent.Right = &FBTNode{Key: rightKey, Value: rightVal}
	t.count += 2
	return nil
}

func (t *FullBinaryTree) RemoveChildren(parentKey int) error {
	parent := t.searchRecursive(t.Root, parentKey)
	if parent == nil {
		return errors.New("parent key not found")
	}
	if parent.Left == nil || parent.Right == nil {
		return errors.New("parent does not have two children to remove")
	}
	if parent.Left.Left != nil || parent.Right.Left != nil {
		return errors.New("can only remove children if they are leaves")
	}

	parent.Left = nil
	parent.Right = nil
	t.count -= 2
	return nil
}

func (t *FullBinaryTree) Search(key int) (string, bool) {
	node := t.searchRecursive(t.Root, key)
	if node == nil {
		return "", false
	}
	return node.Value, true
}

func (t *FullBinaryTree) isFullRecursive(node *FBTNode) bool {
	if node == nil {
		return true
	}
	if node.Left == nil && node.Right == nil {
		return true
	}
	if node.Left != nil && node.Right != nil {
		return t.isFullRecursive(node.Left) && t.isFullRecursive(node.Right)
	}
	return false
}

func (t *FullBinaryTree) IsFull() bool {
	return t.isFullRecursive(t.Root)
}

func (t *FullBinaryTree) Size() int {
	return t.count
}

func (t *FullBinaryTree) Serialize(filename string) error {
	data, err := json.Marshal(t.Root)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (t *FullBinaryTree) Deserialize(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &t.Root)
	if err != nil {
		return err
	}

	t.count = t.countNodes(t.Root)
	return nil
}

func (t *FullBinaryTree) countNodes(node *FBTNode) int {
	if node == nil {
		return 0
	}
	return 1 + t.countNodes(node.Left) + t.countNodes(node.Right)
}
