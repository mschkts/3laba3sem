#ifndef BINARY_TREE_H
#define BINARY_TREE_H

#include <string>
#include <fstream>

struct TreeNode {
    int key;
    std::string value;
    TreeNode* left;
    TreeNode* right;
    TreeNode(int k, const std::string& v) : key(k), value(v), left(nullptr), right(nullptr) {}
};

class BinaryTree {
private:
    TreeNode* root;
    int count;

    TreeNode* insert_recursive(TreeNode* node, int key, const std::string& value);
    TreeNode* remove_recursive(TreeNode* node, int key);
    TreeNode* find_min(TreeNode* node) const;
    void clear_recursive(TreeNode* node);
    TreeNode* search_recursive(TreeNode* node, int key) const;
    
    void serialize_recursive(TreeNode* node, std::ofstream& out) const;
    TreeNode* deserialize_recursive(std::ifstream& in);

public:
    BinaryTree();
    ~BinaryTree();

    void insert(int key, const std::string& value);
    void remove(int key);
    std::string search(int key) const;
    bool contains(int key) const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif