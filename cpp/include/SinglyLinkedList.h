#ifndef SINGLY_LINKED_LIST_H
#define SINGLY_LINKED_LIST_H

#include <string>
#include <fstream>

struct SNode {
    std::string data;
    SNode* next;
    SNode(const std::string& val) : data(val), next(nullptr) {}
};

class SinglyLinkedList {
private:
    SNode* head;
    SNode* tail;
    int count;

public:
    SinglyLinkedList();
    ~SinglyLinkedList();

    void push_back(const std::string& value);
    void push_front(const std::string& value);
    void remove_front();
    void remove_back();
    void remove_value(const std::string& value);
    bool search(const std::string& value) const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif