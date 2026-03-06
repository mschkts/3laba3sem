#include "BinaryTree.h"
#include <stdexcept>

BinaryTree::BinaryTree() : root(nullptr), count(0) {}

BinaryTree::~BinaryTree() {
    clear();
}

TreeNode* BinaryTree::insert_recursive(TreeNode* node, int key, const std::string& value) {
    if (!node) {
        count++;
        return new TreeNode(key, value);
    }
    if (key < node->key) {
        node->left = insert_recursive(node->left, key, value);
    } else if (key > node->key) {
        node->right = insert_recursive(node->right, key, value);
    } else {
        node->value = value; // Update value if key exists
    }
    return node;
}

void BinaryTree::insert(int key, const std::string& value) {
    root = insert_recursive(root, key, value);
}

TreeNode* BinaryTree::find_min(TreeNode* node) const {
    while (node && node->left) {
        node = node->left;
    }
    return node;
}

TreeNode* BinaryTree::remove_recursive(TreeNode* node, int key) {
    if (!node) return nullptr;
    if (key < node->key) {
        node->left = remove_recursive(node->left, key);
    } else if (key > node->key) {
        node->right = remove_recursive(node->right, key);
    } else {
        if (!node->left) {
            TreeNode* temp = node->right;
            delete node;
            count--;
            return temp;
        } else if (!node->right) {
            TreeNode* temp = node->left;
            delete node;
            count--;
            return temp;
        }
        TreeNode* temp = find_min(node->right);
        node->key = temp->key;
        node->value = temp->value;
        node->right = remove_recursive(node->right, temp->key);
    }
    return node;
}

void BinaryTree::remove(int key) {
    root = remove_recursive(root, key);
}

TreeNode* BinaryTree::search_recursive(TreeNode* node, int key) const {
    if (!node || node->key == key) return node;
    if (key < node->key) return search_recursive(node->left, key);
    return search_recursive(node->right, key);
}

std::string BinaryTree::search(int key) const {
    TreeNode* result = search_recursive(root, key);
    if (!result) throw std::out_of_range("Key not found");
    return result->value;
}

bool BinaryTree::contains(int key) const {
    return search_recursive(root, key) != nullptr;
}

int BinaryTree::size() const {
    return count;
}

void BinaryTree::clear_recursive(TreeNode* node) {
    if (node) {
        clear_recursive(node->left);
        clear_recursive(node->right);
        delete node;
    }
}

void BinaryTree::clear() {
    clear_recursive(root);
    root = nullptr;
    count = 0;
}

void BinaryTree::serialize_recursive(TreeNode* node, std::ofstream& out) const {
    if (!node) {
        int marker = -1;
        out.write(reinterpret_cast<const char*>(&marker), sizeof(marker));
        return;
    }
    int marker = 1;
    out.write(reinterpret_cast<const char*>(&marker), sizeof(marker));
    out.write(reinterpret_cast<const char*>(&node->key), sizeof(node->key));
    size_t len = node->value.size();
    out.write(reinterpret_cast<const char*>(&len), sizeof(len));
    out.write(node->value.c_str(), len);
    
    serialize_recursive(node->left, out);
    serialize_recursive(node->right, out);
}

void BinaryTree::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    serialize_recursive(root, out);
}

TreeNode* BinaryTree::deserialize_recursive(std::ifstream& in) {
    int marker;
    in.read(reinterpret_cast<char*>(&marker), sizeof(marker));
    if (marker == -1) return nullptr;
    
    int key;
    in.read(reinterpret_cast<char*>(&key), sizeof(key));
    size_t len;
    in.read(reinterpret_cast<char*>(&len), sizeof(len));
    std::string value(len, '\0');
    in.read(&value[0], len);
    
    TreeNode* node = new TreeNode(key, value);
    node->left = deserialize_recursive(in);
    node->right = deserialize_recursive(in);
    return node;
}

void BinaryTree::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    in.read(reinterpret_cast<char*>(&count), sizeof(count));
    root = deserialize_recursive(in);
}