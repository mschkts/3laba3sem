#ifndef LRU_CACHE_H
#define LRU_CACHE_H

#include <string>
#include <unordered_map>

struct LRUNode {
    std::string key;
    std::string value;
    LRUNode* prev;
    LRUNode* next;
    LRUNode(const std::string& k, const std::string& v) : key(k), value(v), prev(nullptr), next(nullptr) {}
};

class LRUCache {
private:
    int capacity;
    std::unordered_map<std::string, LRUNode*> cache;
    LRUNode* head;
    LRUNode* tail;

    void removeNode(LRUNode* node);
    void addToFront(LRUNode* node);

public:
    LRUCache(int capacity);
    ~LRUCache();

    std::string get(const std::string& key);
    void put(const std::string& key, const std::string& value);
    int size() const;
    void clear();
};

#endif