#ifndef HASH_TABLE_DOUBLE_H
#define HASH_TABLE_DOUBLE_H

#include <string>
#include <fstream>

struct DoubleHashEntry {
    std::string key;
    std::string value;
    bool is_occupied = false;
    bool is_deleted = false;
};

class HashTableDouble {
private:
    DoubleHashEntry* table;
    int capacity;
    int count;

    int hash1(const std::string& key) const;
    int hash2(const std::string& key) const;
    void resize();

public:
    HashTableDouble(int initial_capacity = 16);
    ~HashTableDouble();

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