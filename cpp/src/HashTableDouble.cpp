#include "HashTableDouble.h"
#include <stdexcept>

HashTableDouble::HashTableDouble(int initial_capacity) : capacity(initial_capacity), count(0) {
    table = new DoubleHashEntry[capacity];
}

HashTableDouble::~HashTableDouble() {
    delete[] table;
}

int HashTableDouble::hash1(const std::string& key) const {
    unsigned long hash = 5381;
    for (char c : key) {
        hash = ((hash << 5) + hash) + c;
    }
    return hash % capacity;
}

int HashTableDouble::hash2(const std::string& key) const {
    unsigned long hash = 0;
    for (char c : key) {
        hash = c + (hash << 6) + (hash << 16) - hash;
    }
    int step = hash % capacity;
    if (step % 2 == 0) step++; // Ensure step is odd (coprime to power of 2 capacity)
    return step;
}

void HashTableDouble::resize() {
    int old_capacity = capacity;
    DoubleHashEntry* old_table = table;
    
    capacity *= 2;
    table = new DoubleHashEntry[capacity];
    count = 0;
    
    for (int i = 0; i < old_capacity; ++i) {
        if (old_table[i].is_occupied && !old_table[i].is_deleted) {
            insert(old_table[i].key, old_table[i].value);
        }
    }
    delete[] old_table;
}

void HashTableDouble::insert(const std::string& key, const std::string& value) {
    if (count >= capacity * 0.7) {
        resize();
    }
    
    int index = hash1(key);
    int step = hash2(key);
    
    int first_deleted = -1;
    
    for (int i = 0; i < capacity; ++i) {
        if (!table[index].is_occupied) {
            if (first_deleted != -1) {
                index = first_deleted;
            }
            table[index].key = key;
            table[index].value = value;
            table[index].is_occupied = true;
            table[index].is_deleted = false;
            count++;
            return;
        }
        if (table[index].key == key && !table[index].is_deleted) {
            table[index].value = value; // Update existing
            return;
        }
        if (table[index].is_deleted && first_deleted == -1) {
            first_deleted = index;
        }
        index = (index + step) % capacity;
    }
}

void HashTableDouble::remove(const std::string& key) {
    int index = hash1(key);
    int step = hash2(key);
    
    for (int i = 0; i < capacity; ++i) {
        if (!table[index].is_occupied) {
            return; // Not found
        }
        if (table[index].key == key && !table[index].is_deleted) {
            table[index].is_deleted = true;
            count--;
            return;
        }
        index = (index + step) % capacity;
    }
}

std::string HashTableDouble::get(const std::string& key) const {
    int index = hash1(key);
    int step = hash2(key);
    
    for (int i = 0; i < capacity; ++i) {
        if (!table[index].is_occupied) {
            break;
        }
        if (table[index].key == key && !table[index].is_deleted) {
            return table[index].value;
        }
        index = (index + step) % capacity;
    }
    throw std::out_of_range("Key not found");
}

bool HashTableDouble::contains(const std::string& key) const {
    int index = hash1(key);
    int step = hash2(key);
    
    for (int i = 0; i < capacity; ++i) {
        if (!table[index].is_occupied) {
            return false;
        }
        if (table[index].key == key && !table[index].is_deleted) {
            return true;
        }
        index = (index + step) % capacity;
    }
    return false;
}

int HashTableDouble::size() const {
    return count;
}

void HashTableDouble::clear() {
    for (int i = 0; i < capacity; ++i) {
        table[i].is_occupied = false;
        table[i].is_deleted = false;
    }
    count = 0;
}

void HashTableDouble::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    for (int i = 0; i < capacity; ++i) {
        if (table[i].is_occupied && !table[i].is_deleted) {
            size_t klen = table[i].key.size();
            out.write(reinterpret_cast<const char*>(&klen), sizeof(klen));
            out.write(table[i].key.c_str(), klen);
            
            size_t vlen = table[i].value.size();
            out.write(reinterpret_cast<const char*>(&vlen), sizeof(vlen));
            out.write(table[i].value.c_str(), vlen);
        }
    }
}

void HashTableDouble::deserialize(const std::string& filename) {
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