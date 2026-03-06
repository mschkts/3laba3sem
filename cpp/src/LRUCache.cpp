#include "LRUCache.h"
#include <stdexcept>

LRUCache::LRUCache(int cap) : capacity(cap) {
    head = new LRUNode("", "");
    tail = new LRUNode("", "");
    head->next = tail;
    tail->prev = head;
}

LRUCache::~LRUCache() {
    clear();
    delete head;
    delete tail;
}

void LRUCache::removeNode(LRUNode* node) {
    node->prev->next = node->next;
    node->next->prev = node->prev;
}

void LRUCache::addToFront(LRUNode* node) {
    node->next = head->next;
    node->prev = head;
    head->next->prev = node;
    head->next = node;
}

std::string LRUCache::get(const std::string& key) {
    if (cache.find(key) != cache.end()) {
        LRUNode* node = cache[key];
        removeNode(node);
        addToFront(node);
        return node->value;
    }
    throw std::out_of_range("Key not found");
}

void LRUCache::put(const std::string& key, const std::string& value) {
    if (cache.find(key) != cache.end()) {
        LRUNode* node = cache[key];
        node->value = value;
        removeNode(node);
        addToFront(node);
    } else {
        if (cache.size() >= capacity) {
            LRUNode* lru = tail->prev;
            removeNode(lru);
            cache.erase(lru->key);
            delete lru;
        }
        LRUNode* newNode = new LRUNode(key, value);
        addToFront(newNode);
        cache[key] = newNode;
    }
}

int LRUCache::size() const {
    return cache.size();
}

void LRUCache::clear() {
    for (auto& pair : cache) {
        delete pair.second;
    }
    cache.clear();
    head->next = tail;
    tail->prev = head;
}