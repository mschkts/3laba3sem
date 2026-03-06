#ifndef STACK_H
#define STACK_H

#include <string>
#include <fstream>

struct StNode {
    std::string data;
    StNode* next;
    StNode(const std::string& val) : data(val), next(nullptr) {}
};

class Stack {
private:
    StNode* top_node;
    int count;

public:
    Stack();
    ~Stack();

    void push(const std::string& value);
    void pop();
    std::string top() const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif