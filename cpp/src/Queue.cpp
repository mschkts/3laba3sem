#include "Queue.h"
#include <stdexcept>

Queue::Queue() : head(nullptr), tail(nullptr), count(0) {}

Queue::~Queue() {
    clear();
}

void Queue::push(const std::string& value) {
    QNode* newNode = new QNode(value);
    if (!head) {
        head = tail = newNode;
    } else {
        tail->next = newNode;
        tail = newNode;
    }
    count++;
}

void Queue::pop() {
    if (!head) return;
    QNode* temp = head;
    head = head->next;
    delete temp;
    count--;
    if (!head) tail = nullptr;
}

std::string Queue::front() const {
    if (!head) throw std::out_of_range("Queue is empty");
    return head->data;
}

int Queue::size() const {
    return count;
}

void Queue::clear() {
    while (head) {
        pop();
    }
}

void Queue::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    QNode* current = head;
    while (current) {
        size_t len = current->data.size();
        out.write(reinterpret_cast<const char*>(&len), sizeof(len));
        out.write(current->data.c_str(), len);
        current = current->next;
    }
}

void Queue::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    int new_count;
    in.read(reinterpret_cast<char*>(&new_count), sizeof(new_count));
    for (int i = 0; i < new_count; ++i) {
        size_t len;
        in.read(reinterpret_cast<char*>(&len), sizeof(len));
        std::string str(len, '\0');
        in.read(&str[0], len);
        push(str);
    }
}