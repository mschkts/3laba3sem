#ifndef HASH_TABLE_CUCKOO_H
#define HASH_TABLE_CUCKOO_H

#include <string>
#include <fstream>

struct CuckooEntry {
    std::string key;
    std::string value;
    bool is_occupied = false;
};

class HashTableCuckoo {
private:
    CuckooEntry* table1;
    CuckooEntry* table2;
    int capacity;
    int count;

    int hash1(const std::string& key) const;
    int hash2(const std::string& key) const;
    void rehash();

public:
    HashTableCuckoo(int initial_capacity = 16);
    ~HashTableCuckoo();

    void insert(const std::string& key, const std::string& value);
    void remove(const std::string& key);
    std::string get(const std::string& key) const;
    bool contains(const std::string& key) const;
    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif