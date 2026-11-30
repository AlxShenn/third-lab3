#include "queue.h"
#include <iostream>
#include <fstream>

Queue::Queue() : head(nullptr), tail(nullptr) {}
Queue::~Queue() { clear(); }

void Queue::push(const string& value) {
    Node* newNode = new Node{value, nullptr};
    if (!tail) {
        head = tail = newNode;
        return;
    }
    tail->next = newNode;
    tail = newNode;
}

void Queue::pop() {
    if (isEmpty()) return;
    Node* temp = head;
    head = head->next;
    if (!head) tail = nullptr;
    delete temp;
}

bool Queue::isEmpty() const { return head == nullptr; }

void Queue::print() const {
    if (isEmpty()) return;
    Node* current = head;
    while (current) {
        cout << current->text;
        if (current->next) cout << " -> ";
        current = current->next;
    }
    cout << "\n";
}

void Queue::clear() {
    while (head) {
        Node* temp = head;
        head = head->next;
        delete temp;
    }
    tail = nullptr;
}

void Queue::serializeText(const string& filename) const {
    ofstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    size_t count = 0;
    for (Node* cur = head; cur; cur = cur->next) count++;
    file << count << "\n";
    for (Node* cur = head; cur; cur = cur->next) file << cur->text << "\n";
}

void Queue::deserializeText(const string& filename) {
    ifstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    clear();
    
    size_t count = 0;
    if (!(file >> count)) return;
    file.ignore();
    
    for (size_t i = 0; i < count; ++i) {
        string val;
        getline(file, val);
        push(val);
    }
}

void Queue::serializeBinary(const string& filename) const {
    ofstream file(filename, ios::binary);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    size_t count = 0;
    for (Node* cur = head; cur; cur = cur->next) count++;
    file.write((const char*)&count, sizeof(count));
    for (Node* cur = head; cur; cur = cur->next) {
        size_t len = cur->text.size();
        file.write((const char*)&len, sizeof(len));
        file.write(cur->text.data(), len);
    }
}

void Queue::deserializeBinary(const string& filename) {
    ifstream file(filename, ios::binary);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    clear();
    
    size_t count = 0;
    file.read((char*)&count, sizeof(count));
    for (size_t i = 0; i < count; ++i) {
        size_t len = 0;
        file.read((char*)&len, sizeof(len));
        string val(len, '\0');
        if (len > 0) file.read(&val[0], len);
        push(val);
    }
}