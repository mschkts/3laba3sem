#include "FullBinaryTree.h"
#include <stdexcept>

FullBinaryTree::FullBinaryTree() : root(nullptr), count(0) {}

FullBinaryTree::FullBinaryTree(int root_key, const std::string& root_value) {
    root = new FBTNode(root_key, root_value);
    count = 1;
}

FullBinaryTree::~FullBinaryTree() {
    clear();
}

void FullBinaryTree::set_root(int key, const std::string& value) {
    if (root) {
        clear();
    }
    root = new FBTNode(key, value);
    count = 1;
}

FBTNode* FullBinaryTree::search_recursive(FBTNode* node, int key) const {
    if (!node) return nullptr;
    if (node->key == key) return node;
    
    FBTNode* left_result = search_recursive(node->left, key);
    if (left_result) return left_result;
    
    return search_recursive(node->right, key);
}

void FullBinaryTree::insert_children(int parent_key, int left_key, const std::string& left_val, int right_key, const std::string& right_val) {
    FBTNode* parent = search_recursive(root, parent_key);
    if (!parent) {
        throw std::invalid_argument("Parent key not found");
    }
    if (parent->left != nullptr || parent->right != nullptr) {
        throw std::logic_error("Parent already has children. In a Full Binary Tree, you can only add children to a leaf node.");
    }
    
    parent->left = new FBTNode(left_key, left_val);
    parent->right = new FBTNode(right_key, right_val);
    count += 2;
}

void FullBinaryTree::remove_children(int parent_key) {
    FBTNode* parent = search_recursive(root, parent_key);
    if (!parent) {
        throw std::invalid_argument("Parent key not found");
    }
    if (!parent->left || !parent->right) {
        throw std::logic_error("Parent does not have two children to remove.");
    }
    if (parent->left->left != nullptr || parent->right->left != nullptr) {
        throw std::logic_error("Can only remove children if they are leaves to maintain Full Binary Tree property.");
    }
    
    delete parent->left;
    delete parent->right;
    parent->left = nullptr;
    parent->right = nullptr;
    count -= 2;
}

std::string FullBinaryTree::search(int key) const {
    FBTNode* result = search_recursive(root, key);
    if (!result) throw std::out_of_range("Key not found");
    return result->value;
}

bool FullBinaryTree::contains(int key) const {
    return search_recursive(root, key) != nullptr;
}

bool FullBinaryTree::is_full_recursive(FBTNode* node) const {
    if (!node) return true;
    if (!node->left && !node->right) return true;
    if (node->left && node->right) {
        return is_full_recursive(node->left) && is_full_recursive(node->right);
    }
    return false;
}

bool FullBinaryTree::is_full() const {
    return is_full_recursive(root);
}

int FullBinaryTree::size() const {
    return count;
}

void FullBinaryTree::clear_recursive(FBTNode* node) {
    if (node) {
        clear_recursive(node->left);
        clear_recursive(node->right);
        delete node;
    }
}

void FullBinaryTree::clear() {
    clear_recursive(root);
    root = nullptr;
    count = 0;
}

void FullBinaryTree::serialize_recursive(FBTNode* node, std::ofstream& out) const {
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

void FullBinaryTree::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    serialize_recursive(root, out);
}

FBTNode* FullBinaryTree::deserialize_recursive(std::ifstream& in) {
    int marker;
    in.read(reinterpret_cast<char*>(&marker), sizeof(marker));
    if (marker == -1) return nullptr;
    
    int key;
    in.read(reinterpret_cast<char*>(&key), sizeof(key));
    size_t len;
    in.read(reinterpret_cast<char*>(&len), sizeof(len));
    std::string value(len, '\0');
    in.read(&value[0], len);
    
    FBTNode* node = new FBTNode(key, value);
    node->left = deserialize_recursive(in);
    node->right = deserialize_recursive(in);
    return node;
}

void FullBinaryTree::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    in.read(reinterpret_cast<char*>(&count), sizeof(count));
    root = deserialize_recursive(in);
}