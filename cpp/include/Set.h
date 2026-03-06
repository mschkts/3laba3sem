#ifndef SET_H
#define SET_H

#include <string>
#include <fstream>

// Using a hash table approach to achieve O(1) average time complexity
// for add, remove, and check operations as required by the assignment.

struct SetNode {
    std::string value;
    SetNode* next;
    SetNode(const std::string& v) : value(v), next(nullptr) {}
};

class Set {
private:
    SetNode** table;
    int capacity;
    int count;

    int hash_function(const std::string& value) const;
    void resize();

public:
    Set(int initial_capacity = 16);
    ~Set();

    // Core operations required by assignment
    void SETADD(const std::string& value);
    void SETDEL(const std::string& value);
    bool SET_AT(const std::string& value) const;

    int size() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif