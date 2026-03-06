#include "Array.h"
#include <stdexcept>
#include <iostream>

Array::Array(int start_size) : count(0), max_size(start_size) {
    elements = new std::string[max_size];
}

Array::~Array() {
    delete[] elements;
}

void Array::resize(int new_size) {
    std::string* new_elements = new std::string[new_size];
    for (int i = 0; i < count; ++i) {
        new_elements[i] = elements[i];
    }
    delete[] elements;
    elements = new_elements;
    max_size = new_size;
}

void Array::push(const std::string& value) {
    if (count == max_size) {
        resize(max_size * 2);
    }
    elements[count++] = value;
}

void Array::pop() {
    if (count == 0) {
        throw std::out_of_range("Array is empty");
    }
    count--;
}

void Array::insert_at(int position, const std::string& value) {
    if (position < 0 || position > count) {
        throw std::out_of_range("Index out of bounds");
    }
    if (count == max_size) {
        resize(max_size * 2);
    }
    for (int i = count; i > position; --i) {
        elements[i] = elements[i - 1];
    }
    elements[position] = value;
    count++;
}

std::string Array::get(int position) const {
    if (position < 0 || position >= count) {
        throw std::out_of_range("Index out of bounds");
    }
    return elements[position];
}

void Array::remove_at(int position) {
    if (position < 0 || position >= count) {
        throw std::out_of_range("Index out of bounds");
    }
    for (int i = position; i < count - 1; ++i) {
        elements[i] = elements[i + 1];
    }
    count--;
}

void Array::set(int position, const std::string& value) {
    if (position < 0 || position >= count) {
        throw std::out_of_range("Index out of bounds");
    }
    elements[position] = value;
}

int Array::find(const std::string& value) const {
    for (int i = 0; i < count; ++i) {
        if (elements[i] == value) {
            return i;
        }
    }
    return -1;
}

int Array::size() const {
    return count;
}

int Array::get_capacity() const {
    return max_size;
}

void Array::clear() {
    count = 0;
}

void Array::serialize(const std::string& filename) const {
    std::ofstream out(filename, std::ios::binary);
    if (!out) throw std::runtime_error("Cannot open file for writing");
    out.write(reinterpret_cast<const char*>(&count), sizeof(count));
    for (int i = 0; i < count; ++i) {
        size_t len = elements[i].size();
        out.write(reinterpret_cast<const char*>(&len), sizeof(len));
        out.write(elements[i].c_str(), len);
    }
}

void Array::deserialize(const std::string& filename) {
    std::ifstream in(filename, std::ios::binary);
    if (!in) throw std::runtime_error("Cannot open file for reading");
    clear();
    int new_count;
    in.read(reinterpret_cast<char*>(&new_count), sizeof(new_count));
    for (int i = 0; i < new_count; ++i) {
        size_t len;
        in.read(reinterpret_cast<char*>(&len), sizeof(len));
        std::string str(len, '\0');
        in.read(&str[0], len);
        push(str);
    }
}