#include "hashSet.h"
#include <fstream>

template <typename T>
size_t HashSet<T>::hash(const T& key) const {
    return std::hash<T>{}(key) % capacity;
}

template <typename T>
HashSet<T>::HashSet(size_t cap) : capacity(cap), size(0) {
    table = new Node*[capacity];
    for (size_t i = 0; i < capacity; ++i) {
        table[i] = nullptr;
    }
}

template <typename T>
HashSet<T>::~HashSet() { 
    free(); 
    delete[] table; 
}

template <typename T>
void HashSet<T>::free() {
    for (size_t i = 0; i < capacity; ++i) {
        Node* cur = table[i];
        while (cur) {
            Node* next = cur->next;
            delete cur;
            cur = next;
        }
        table[i] = nullptr;
    }
    size = 0;
}

template <typename T>
void HashSet<T>::add(const T& value) {
    size_t idx = hash(value);
    Node* cur = table[idx];
    while (cur) {
        if (cur->data == value) return;
        cur = cur->next;
    }
    table[idx] = new Node(value, table[idx]);
    size++;
}

template <typename T>
bool HashSet<T>::remove(const T& value) {
    size_t idx = hash(value);
    Node* cur = table[idx];
    Node* prev = nullptr;
    while (cur) {
        if (cur->data == value) {
            if (prev) prev->next = cur->next;
            else table[idx] = cur->next;
            delete cur;
            size--;
            return true;
        }
        prev = cur;
        cur = cur->next;
    }
    return false;
}

template <typename T>
bool HashSet<T>::contains(const T& value) const {
    size_t idx = hash(value);
    Node* cur = table[idx];
    while (cur) {
        if (cur->data == value) return true;
        cur = cur->next;
    }
    return false;
}

template <typename T>
size_t HashSet<T>::getSize() const { return size; }

template <typename T>
T* HashSet<T>::getAll() const {
    if (size == 0) return nullptr;
    T* result = new T[size];
    size_t index = 0;
    for (size_t i = 0; i < capacity; ++i) {
        Node* cur = table[i];
        while (cur) {
            result[index++] = cur->data;
            cur = cur->next;
        }
    }
    return result;
}

template <typename T>
void HashSet<T>::serializeText(const string& filename) const {
    ofstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    file << size << "\n";
    for (size_t i = 0; i < capacity; ++i) {
        for (Node* cur = table[i]; cur; cur = cur->next) {
            file << cur->data << "\n";
        }
    }
}

template <typename T>
void HashSet<T>::deserializeText(const string& filename) {
    ifstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    free();
    
    size_t count = 0;
    if (!(file >> count)) return;
    
    for (size_t i = 0; i < count; ++i) {
        T val;
        file >> val;
        add(val);
    }
}

template <typename T>
void HashSet<T>::serializeBinary(const string& filename) const {
    ofstream file(filename, ios::binary);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    size_t cap = capacity;
    size_t sz = size;
    file.write((const char*)&cap, sizeof(cap));
    file.write((const char*)&sz, sizeof(sz));
    
    for (size_t i = 0; i < capacity; ++i) {
        for (Node* cur = table[i]; cur; cur = cur->next) {
            size_t len = cur->data.size();
            file.write((const char*)&len, sizeof(len));
            file.write(cur->data.data(), len);
        }
    }
}

template <typename T>
void HashSet<T>::deserializeBinary(const string& filename) {
    ifstream file(filename, ios::binary);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    free();
    delete[] table;
    
    size_t cap = 0, sz = 0;
    file.read((char*)&cap, sizeof(cap));
    file.read((char*)&sz, sizeof(sz));
    
    capacity = (cap > 0) ? cap : 1000;
    size = 0;
    table = new Node*[capacity];
    for (size_t i = 0; i < capacity; ++i) table[i] = nullptr;
    
    for (size_t i = 0; i < sz; ++i) {
        size_t len = 0;
        file.read((char*)&len, sizeof(len));
        string val(len, '\0');
        if (len > 0) file.read(&val[0], len);
        add(val);
    }
}

template class HashSet<string>;