#include "HashTableCuckoo.h"
#include <stdexcept>
#include <algorithm>

HashTableCuckoo::HashTableCuckoo(int initial_capacity) : capacity(initial_capacity), count(0) {
    table1 = new CuckooEntry[capacity];
    table2 = new CuckooEntry[capacity];
}

HashTableCuckoo::~HashTableCuckoo() {
    delete[] table1;
    delete[] table2;
}

int HashTableCuckoo::hash1(const std::string& key) const {
    unsigned long hash = 5381;
    for (char c : key) {
        hash = ((hash << 5) + hash) + c;
    }
    return hash % capacity;
}

int HashTableCuckoo::hash2(const std::string& key) const {
    unsigned long hash = 0;
    for (char c : key) {
        hash = c + (hash << 6) + (hash << 16) - hash;
    }
    return hash % capacity;
}

void HashTableCuckoo::rehash() {
    int old_capacity = capacity;
    CuckooEntry* old_table1 = table1;
    CuckooEntry* old_table2 = table2;
    
    capacity *= 2;
    table1 = new CuckooEntry[capacity];
    table2 = new CuckooEntry[capacity];
    count = 0;
    
    for (int i = 0; i < old_capacity; ++i) {
        if (old_table1[i].is_occupied) {
            insert(old_table1[i].key, old_table1[i].value);
        }
        if (old_table2[i].is_occupied) {
            insert(old_table2[i].key, old_table2[i].value);
        }
    }
    
    delete[] old_table1;
    delete[] old_table2;
}

void HashTableCuckoo::insert(const std::string& key, const std::string& value) {
    if (contains(key)) {
        // Update existing
        int idx1 = hash1(key);
        if (table1[idx1].is_occupied && table1[idx1].key == key) {
            table1[idx1].value = value;
            return;
        }
        int idx2 = hash2(key);
        if (table2[idx2].is_occupied && table2[idx2].key == key) {
            table2[idx2].value = value;
            return;
        }
    }

    if (count >= capacity) {
        rehash();
    }

    std::string current_key = key;
    std::string current_value = value;
    
    int max_loop = 50; // Threshold to detect cycles
    
    for (int i = 0; i < max_loop; ++i) {
        int idx1 = hash1(current_key);
        if (!table1[idx1].is_occupied) {
            table1[idx1].key = current_key;
            table1[idx1].value = current_value;
            table1[idx1].is_occupied = true;
            count++;
            return;
        }
        
        // Evict from table1
        std::swap(current_key, table1[idx1].key);
        std::swap(current_value, table1[idx1].value);
        
        int idx2 = hash2(current_key);
        if (!table2[idx2].is_occupied) {
            table2[idx2].key = current_key;
            table2[idx2].value = current_value;
            table2[idx2].is_occupied = true;
            count++;
            return;
        }
        
        // Evict from table2
        std::swap(current_key, table2[idx2].key);
        std::swap(current_value, table2[idx2].value);
    }
    
    // If we reach here, we have a cycle
    rehash();
    insert(current_key, current_value);
}

void HashTableCuckoo::remove(const std::string& key) {
    int idx1 = hash1(key);
    if (table1[idx1].is_occupied && table1[idx1].key == key) {
        table1[idx1].is_occupied = false;
        count--;
        return;
    }
    
    int idx2 = hash2(key);
    if (table2[idx2].is_occupied && table2[idx2].key == key) {
        table2[idx2].is_occupied = false;
        count--;
        return;
    }
}

std::string HashTableCuckoo::get(const std::string& key) const {
    int idx1 = hash1(key);
    if (table1[idx1].is_occupied && table1[idx1].key == key) {
        return table1[idx1].value;
    }
    
    int idx2 = hash2(key);
    if (table2[idx2].is_occupied && table2[idx2].key == key) {
        return table2[idx2].value;
    }
    
    throw std::out_of_range("Key not found");
}

bool HashTableCuckoo::contains(const std::string& key) const {
    int idx1 = hash1(key);
    if (table1[idx1].is_occupied && table1[idx1].key == key) {
        return true;
    }
    
    int idx2 = hash2(key);
    if (table2[idx2].is_occupied && table2[idx2].key == key) {
        return true;
    }
    
    return false;
}

int HashTableCuckoo::size() const {
    return count;
}

void HashTableCuckoo::clear() {
    for (int i = 0; i < capacity; ++i) {
        table1[i].is_occupied = false;
        table2[i].is_occupied = false;
    }
    count = 0;
}

void HashTableCuckoo::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    
    auto write_entry = [&out](const CuckooEntry& entry) {
        if (entry.is_occupied) {
            size_t klen = entry.key.size();
            out.write(reinterpret_cast<const char*>(&klen), sizeof(klen));
            out.write(entry.key.c_str(), klen);
            
            size_t vlen = entry.value.size();
            out.write(reinterpret_cast<const char*>(&vlen), sizeof(vlen));
            out.write(entry.value.c_str(), vlen);
        }
    };
    
    for (int i = 0; i < capacity; ++i) {
        write_entry(table1[i]);
        write_entry(table2[i]);
    }
}

void HashTableCuckoo::deserialize(const std::string& filename) {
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