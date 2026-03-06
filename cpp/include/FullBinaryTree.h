#ifndef FULL_BINARY_TREE_H
#define FULL_BINARY_TREE_H

#include <string>
#include <fstream>

struct FBTNode {
    int key;
    std::string value;
    FBTNode* left;
    FBTNode* right;
    FBTNode(int k, const std::string& v) : key(k), value(v), left(nullptr), right(nullptr) {}
};

class FullBinaryTree {
private:
    FBTNode* root;
    int count;

    FBTNode* search_recursive(FBTNode* node, int key) const;
    void clear_recursive(FBTNode* node);
    bool is_full_recursive(FBTNode* node) const;
    void serialize_recursive(FBTNode* node, std::ofstream& out) const;
    FBTNode* deserialize_recursive(std::ifstream& in);

public:
    FullBinaryTree();
    FullBinaryTree(int root_key, const std::string& root_value);
    ~FullBinaryTree();

    void set_root(int key, const std::string& value);
    void insert_children(int parent_key, int left_key, const std::string& left_val, int right_key, const std::string& right_val);
    void remove_children(int parent_key);
    
    std::string search(int key) const;
    bool contains(int key) const;
    bool is_full() const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif