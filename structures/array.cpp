#include "array.h"
#include <fstream>
#include <cstdint>

void Array::resize() {
    size_t newCapacity = (capacity == 0) ? 4 : capacity * 2;
    string* newData = new string[newCapacity];
    for (size_t i = 0; i < size; ++i) {
        newData[i] = data[i];
    }
    delete[] data;
    data = newData;
    capacity = newCapacity;
}

Array::Array(size_t cap) : size(0), capacity(cap) {
    data = (capacity > 0) ? new string[capacity] : nullptr;
}

Array::~Array() { 
    delete[] data; 
}

void Array::addEnd(const string& text) {
    if (size == capacity) resize();
    data[size++] = text;
}

void Array::addIndex(const string& text, size_t index) {
    if (index > size) return;
    if (size == capacity) resize();
    for (size_t i = size; i > index; --i) {
        data[i] = data[i - 1];
    }
    data[index] = text;
    size++;
}

string Array::get(size_t index) const {
    if (index >= size) return "";
    return data[index];
}

void Array::removeIndex(size_t index) {
    if (index >= size) return;
    for (size_t i = index; i < size - 1; ++i) {
        data[i] = data[i + 1];
    }
    size--;
}

size_t Array::length() const { 
    return size; 
}

void Array::print() const {
    for (size_t i = 0; i < size; ++i) {
        cout << data[i] << " ";
    }
    cout << "\n";
}

void Array::set(size_t index, const string& text) {
    if (index >= size) return;
    data[index] = text;
}

void Array::serializeText(const string& filename) const {
    ofstream file(filename);
    if (!file.is_open()) throw runtime_error("Couldn't open this file!");
    file << size << "\n";
    for (size_t i = 0; i < size; ++i) {
        file << data[i] << "\n";
    }
}

void Array::deserializeText(const string& filename) {
    ifstream file(filename);
    if (!file.is_open()) throw runtime_error("Couldn't open this file!");

    delete[] data;
    data = nullptr;
    size = 0;
    capacity = 0;

    size_t count = 0;
    if (!(file >> count)) return;
    file.ignore();
    
    for (size_t i = 0; i < count; ++i) {
        string val;
        getline(file, val);
        addEnd(val);
    }
}

void Array::serializeBinary(const string& filename) const {
    ofstream file(filename, ios::binary);
    if (!file.is_open()) throw runtime_error("Couldn't open this file!");
    
    file.write((const char*)&size, sizeof(size));
    for (size_t i = 0; i < size; ++i) {
        size_t len = data[i].size();
        file.write((const char*)&len, sizeof(len));
        file.write(data[i].data(), len);
    }
}

void Array::deserializeBinary(const string& filename) {
    ifstream file(filename, ios::binary);
    if (!file.is_open()) throw runtime_error("Couldn't open this file!");
    
    delete[] data;
    data = nullptr;
    size = 0;
    capacity = 0;

    size_t count = 0;
    file.read((char*)&count, sizeof(count));
    
    for (size_t i = 0; i < count; ++i) {
        size_t len = 0;
        file.read((char*)&len, sizeof(len));
        string val(len, '\0');
        if (len > 0) file.read(&val[0], len);
        addEnd(val);
    }
}