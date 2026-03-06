#include "SinglyLinkedList.h"
#include <stdexcept>

SinglyLinkedList::SinglyLinkedList() : head(nullptr), tail(nullptr), count(0) {}

SinglyLinkedList::~SinglyLinkedList() {
    clear();
}

void SinglyLinkedList::push_back(const std::string& value) {
    SNode* newNode = new SNode(value);
    if (!head) {
        head = tail = newNode;
    } else {
        tail->next = newNode;
        tail = newNode;
    }
    count++;
}

void SinglyLinkedList::push_front(const std::string& value) {
    SNode* newNode = new SNode(value);
    if (!head) {
        head = tail = newNode;
    } else {
        newNode->next = head;
        head = newNode;
    }
    count++;
}

void SinglyLinkedList::remove_front() {
    if (!head) return;
    SNode* temp = head;
    head = head->next;
    delete temp;
    count--;
    if (!head) tail = nullptr;
}

void SinglyLinkedList::remove_back() {
    if (!head) return;
    if (head == tail) {
        delete head;
        head = tail = nullptr;
    } else {
        SNode* current = head;
        while (current->next != tail) {
            current = current->next;
        }
        delete tail;
        tail = current;
        tail->next = nullptr;
    }
    count--;
}

void SinglyLinkedList::remove_value(const std::string& value) {
    if (!head) return;
    if (head->data == value) {
        remove_front();
        return;
    }
    SNode* current = head;
    while (current->next && current->next->data != value) {
        current = current->next;
    }
    if (current->next) {
        SNode* temp = current->next;
        current->next = temp->next;
        if (temp == tail) tail = current;
        delete temp;
        count--;
    }
}

bool SinglyLinkedList::search(const std::string& value) const {
    SNode* current = head;
    while (current) {
        if (current->data == value) return true;
        current = current->next;
    }
    return false;
}

int SinglyLinkedList::size() const {
    return count;
}

void SinglyLinkedList::clear() {
    while (head) {
        remove_front();
    }
}

void SinglyLinkedList::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    SNode* current = head;
    while (current) {
        size_t len = current->data.size();
        out.write(reinterpret_cast<const char*>(&len), sizeof(len));
        out.write(current->data.c_str(), len);
        current = current->next;
    }
}

void SinglyLinkedList::deserialize(const std::string& filename) {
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