#ifndef QUEUE_H
#define QUEUE_H

#include <string>
#include <fstream>

struct QNode {
    std::string data;
    QNode* next;
    QNode(const std::string& val) : data(val), next(nullptr) {}
};

class Queue {
private:
    QNode* head;
    QNode* tail;
    int count;

public:
    Queue();
    ~Queue();

    void push(const std::string& value);
    void pop();
    std::string front() const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif