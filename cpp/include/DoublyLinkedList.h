#ifndef DOUBLY_LINKED_LIST_H
#define DOUBLY_LINKED_LIST_H

#include <string>
#include <fstream>

struct DNode {
    std::string data;
    DNode* next;
    DNode* prev;
    DNode(const std::string& val) : data(val), next(nullptr), prev(nullptr) {}
};

class DoublyLinkedList {
private:
    DNode* head;
    DNode* tail;
    int count;

public:
    DoublyLinkedList();
    ~DoublyLinkedList();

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