#include "Stack.h"
#include <stdexcept>

Stack::Stack() : top_node(nullptr), count(0) {}

Stack::~Stack() {
    clear();
}

void Stack::push(const std::string& value) {
    StNode* newNode = new StNode(value);
    newNode->next = top_node;
    top_node = newNode;
    count++;
}

void Stack::pop() {
    if (!top_node) return;
    StNode* temp = top_node;
    top_node = top_node->next;
    delete temp;
    count--;
}

std::string Stack::top() const {
    if (!top_node) throw std::out_of_range("Stack is empty");
    return top_node->data;
}

int Stack::size() const {
    return count;
}

void Stack::clear() {
    while (top_node) {
        pop();
    }
}

void Stack::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    
    // To preserve order, we need to reverse or just write from top to bottom
    // and then push in reverse order during deserialization.
    // Let's write from top to bottom.
    StNode* current = top_node;
    while (current) {
        size_t len = current->data.size();
        out.write(reinterpret_cast<const char*>(&len), sizeof(len));
        out.write(current->data.c_str(), len);
        current = current->next;
    }
}

void Stack::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    int new_count;
    in.read(reinterpret_cast<char*>(&new_count), sizeof(new_count));
    
    // Read elements. Since they were written top to bottom, 
    // pushing them directly will reverse the stack.
    // We need to store them temporarily and push in reverse.
    std::string* temp = new std::string[new_count];
    for (int i = 0; i < new_count; ++i) {
        size_t len;
        in.read(reinterpret_cast<char*>(&len), sizeof(len));
        std::string str(len, '\0');
        in.read(&str[0], len);
        temp[i] = str;
    }
    for (int i = new_count - 1; i >= 0; --i) {
        push(temp[i]);
    }
    delete[] temp;
}