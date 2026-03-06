#ifndef HASH_TABLE_H
#define HASH_TABLE_H

#include <string>
#include <fstream>

struct HashNode {
    std::string key;
    std::string value;
    HashNode* next;
    HashNode(const std::string& k, const std::string& v) : key(k), value(v), next(nullptr) {}
};

class HashTable {
private:
    HashNode** table;
    int capacity;
    int count;

    int hash_function(const std::string& key) const;
    void resize();

public:
    HashTable(int initial_capacity = 16);
    ~HashTable();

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