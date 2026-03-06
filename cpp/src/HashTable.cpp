#include "HashTable.h"
#include <stdexcept>

HashTable::HashTable(int initial_capacity) : capacity(initial_capacity), count(0) {
    table = new HashNode*[capacity];
    for (int i = 0; i < capacity; ++i) {
        table[i] = nullptr;
    }
}

HashTable::~HashTable() {
    clear();
    delete[] table;
}

int HashTable::hash_function(const std::string& key) const {
    unsigned long hash = 5381;
    for (char c : key) {
        hash = ((hash << 5) + hash) + c; /* hash * 33 + c */
    }
    return hash % capacity;
}

void HashTable::resize() {
    int old_capacity = capacity;
    HashNode** old_table = table;
    
    capacity *= 2;
    table = new HashNode*[capacity];
    for (int i = 0; i < capacity; ++i) {
        table[i] = nullptr;
    }
    count = 0;
    
    for (int i = 0; i < old_capacity; ++i) {
        HashNode* current = old_table[i];
        while (current) {
            insert(current->key, current->value);
            HashNode* temp = current;
            current = current->next;
            delete temp;
        }
    }
    delete[] old_table;
}

void HashTable::insert(const std::string& key, const std::string& value) {
    if (count >= capacity * 0.75) {
        resize();
    }
    int index = hash_function(key);
    HashNode* current = table[index];
    while (current) {
        if (current->key == key) {
            current->value = value;
            return;
        }
        current = current->next;
    }
    HashNode* newNode = new HashNode(key, value);
    newNode->next = table[index];
    table[index] = newNode;
    count++;
}

void HashTable::remove(const std::string& key) {
    int index = hash_function(key);
    HashNode* current = table[index];
    HashNode* prev = nullptr;
    while (current) {
        if (current->key == key) {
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

std::string HashTable::get(const std::string& key) const {
    int index = hash_function(key);
    HashNode* current = table[index];
    while (current) {
        if (current->key == key) {
            return current->value;
        }
        current = current->next;
    }
    throw std::out_of_range("Key not found");
}

bool HashTable::contains(const std::string& key) const {
    int index = hash_function(key);
    HashNode* current = table[index];
    while (current) {
        if (current->key == key) {
            return true;
        }
        current = current->next;
    }
    return false;
}

int HashTable::size() const {
    return count;
}

void HashTable::clear() {
    for (int i = 0; i < capacity; ++i) {
        HashNode* current = table[i];
        while (current) {
            HashNode* temp = current;
            current = current->next;
            delete temp;
        }
        table[i] = nullptr;
    }
    count = 0;
}

void HashTable::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    for (int i = 0; i < capacity; ++i) {
        HashNode* current = table[i];
        while (current) {
            size_t klen = current->key.size();
            out.write(reinterpret_cast<const char*>(&klen), sizeof(klen));
            out.write(current->key.c_str(), klen);
            
            size_t vlen = current->value.size();
            out.write(reinterpret_cast<const char*>(&vlen), sizeof(vlen));
            out.write(current->value.c_str(), vlen);
            
            current = current->next;
        }
    }
}

void HashTable::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    int new_count;
    in.read(reinterpret_cast<char*>(&new_count), sizeof(new_count));
    for (int i = 0; i < new_count; ++i) {
        size_t klen;
        in.read(reinterpret_cast<char*>(&klen), sizeof(klen));
        std::string key(klen, '\0');
        in.read(&key[0], klen);
        
        size_t vlen;
        in.read(reinterpret_cast<char*>(&vlen), sizeof(vlen));
        std::string value(vlen, '\0');
        in.read(&value[0], vlen);
        
        insert(key, value);
    }
}