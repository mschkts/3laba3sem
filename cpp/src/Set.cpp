#include "Set.h"
#include <stdexcept>

Set::Set(int initial_capacity) : capacity(initial_capacity), count(0) {
    table = new SetNode*[capacity];
    for (int i = 0; i < capacity; ++i) {
        table[i] = nullptr;
    }
}

Set::~Set() {
    clear();
    delete[] table;
}

int Set::hash_function(const std::string& value) const {
    unsigned long hash = 5381;
    for (char c : value) {
        hash = ((hash << 5) + hash) + c; /* hash * 33 + c */
    }
    return hash % capacity;
}

void Set::resize() {
    int old_capacity = capacity;
    SetNode** old_table = table;
    
    capacity *= 2;
    table = new SetNode*[capacity];
    for (int i = 0; i < capacity; ++i) {
        table[i] = nullptr;
    }
    count = 0;
    
    for (int i = 0; i < old_capacity; ++i) {
        SetNode* current = old_table[i];
        while (current) {
            SETADD(current->value);
            SetNode* temp = current;
            current = current->next;
            delete temp;
        }
    }
    delete[] old_table;
}

void Set::SETADD(const std::string& value) {
    if (SET_AT(value)) {
        return; // Element already exists, sets only store unique elements
    }

    if (count >= capacity * 0.75) {
        resize();
    }
    
    int index = hash_function(value);
    SetNode* newNode = new SetNode(value);
    newNode->next = table[index];
    table[index] = newNode;
    count++;
}

void Set::SETDEL(const std::string& value) {
    int index = hash_function(value);
    SetNode* current = table[index];
    SetNode* prev = nullptr;
    
    while (current) {
        if (current->value == value) {
            if (prev) {
                prev->next = current->next;
            } else {
                table[index] = current->next;
            }
            delete current;
            count--;
            return;
        }
        prev = current;
        current = current->next;
    }
}

bool Set::SET_AT(const std::string& value) const {
    int index = hash_function(value);
    SetNode* current = table[index];
    
    while (current) {
        if (current->value == value) {
            return true;
        }
        current = current->next;
    }
    return false;
}

int Set::size() const {
    return count;
}

void Set::clear() {
    for (int i = 0; i < capacity; ++i) {
        SetNode* current = table[i];
        while (current) {
            SetNode* temp = current;
            current = current->next;
            delete temp;
        }
        table[i] = nullptr;
    }
    count = 0;
}

void Set::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    for (int i = 0; i < capacity; ++i) {
        SetNode* current = table[i];
        while (current) {
            size_t len = current->value.size();
            out.write(reinterpret_cast<const char*>(&len), sizeof(len));
            out.write(current->value.c_str(), len);
            current = current->next;
        }
    }
}

void Set::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    
    clear();
    int new_count;
    in.read(reinterpret_cast<char*>(&new_count), sizeof(new_count));
    
    for (int i = 0; i < new_count; ++i) {
        size_t len;
        in.read(reinterpret_cast<char*>(&len), sizeof(len));
        std::string value(len, '\0');
        in.read(&value[0], len);
        SETADD(value);
    }
}