#include "DoublyLinkedList.h"
#include <stdexcept>

DoublyLinkedList::DoublyLinkedList() : head(nullptr), tail(nullptr), count(0) {}

DoublyLinkedList::~DoublyLinkedList() {
    clear();
}

void DoublyLinkedList::push_back(const std::string& value) {
    DNode* newNode = new DNode(value);
    if (!head) {
        head = tail = newNode;
    } else {
        tail->next = newNode;
        newNode->prev = tail;
        tail = newNode;
    }
    count++;
}

void DoublyLinkedList::push_front(const std::string& value) {
    DNode* newNode = new DNode(value);
    if (!head) {
        head = tail = newNode;
    } else {
        newNode->next = head;
        head->prev = newNode;
        head = newNode;
    }
    count++;
}

void DoublyLinkedList::remove_front() {
    if (!head) return;
    DNode* temp = head;
    head = head->next;
    if (head) head->prev = nullptr;
    else tail = nullptr;
    delete temp;
    count--;
}

void DoublyLinkedList::remove_back() {
    if (!tail) return;
    DNode* temp = tail;
    tail = tail->prev;
    if (tail) tail->next = nullptr;
    else head = nullptr;
    delete temp;
    count--;
}

void DoublyLinkedList::remove_value(const std::string& value) {
    DNode* current = head;
    while (current) {
        if (current->data == value) {
            if (current->prev) current->prev->next = current->next;
            else head = current->next;
            
            if (current->next) current->next->prev = current->prev;
            else tail = current->prev;
            
            delete current;
            count--;
            return;
        }
        current = current->next;
    }
}

bool DoublyLinkedList::search(const std::string& value) const {
    DNode* current = head;
    while (current) {
        if (current->data == value) return true;
        current = current->next;
    }
    return false;
}

int DoublyLinkedList::size() const {
    return count;
}

void DoublyLinkedList::clear() {
    while (head) {
        remove_front();
    }
}

void DoublyLinkedList::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    DNode* current = head;
    while (current) {
        size_t len = current->data.size();
        out.write(reinterpret_cast<const char*>(&len), sizeof(len));
        out.write(current->data.c_str(), len);
        current = current->next;
    }
}

void DoublyLinkedList::deserialize(const std::string& filename) {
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
        push_back(str);
    }
}