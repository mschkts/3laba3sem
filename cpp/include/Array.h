#ifndef ARRAY_H
#define ARRAY_H

#include <string>
#include <fstream>

class Array {
private:
    std::string* elements;
    int count;
    int max_size;

    void resize(int new_size);

public:
    Array(int start_size = 10);
    ~Array();

    void push(const std::string& value);
    void pop();
    void insert_at(int position, const std::string& value);
    std::string get(int position) const;
    void remove_at(int position);
    void set(int position, const std::string& value);
    int find(const std::string& value) const;
    int size() const;
    int get_capacity() const;
    void clear();

    // Serialization
    void serialize(const std::string& filename) const;
    void deserialize(const std::string& filename);
};

#endif