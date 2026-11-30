#include "dlist.h"
#include <iostream>
#include <fstream>

Dlist::Dlist() : head(nullptr), tail(nullptr) {}
Dlist::~Dlist() { clear(); }

void Dlist::pushHead(const string& value) {
    Node* newNode = new Node{value, head, nullptr};
    if (!head) {
        head = tail = newNode;
    } else {
        head->prev = newNode;
        head = newNode;
    }
}

void Dlist::pushTail(const string& value) {
    Node* newNode = new Node{value, nullptr, tail};
    if (!tail) {
        head = tail = newNode;
    } else {
        tail->next = newNode;
        tail = newNode;
    }
}

void Dlist::pushAfter(const string& target, const string& value) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current) {
        Node* newNode = new Node{value, current->next, current};
        if (current->next) current->next->prev = newNode;
        else tail = newNode;
        current->next = newNode;
    }
}

void Dlist::pushBefore(const string& target, const string& value) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current) {
        Node* newNode = new Node{value, current, current->prev};
        if (current->prev) current->prev->next = newNode;
        else head = newNode;
        current->prev = newNode;
    }
}

void Dlist::deleteHead() {
    if (!head) return;
    Node* temp = head;
    head = head->next;
    if (head) head->prev = nullptr;
    else tail = nullptr;
    delete temp;
}

void Dlist::deleteTail() {
    if (!tail) return;
    Node* temp = tail;
    tail = tail->prev;
    if (tail) tail->next = nullptr;
    else head = nullptr;
    delete temp;
}

void Dlist::deleteAfter(const string& target) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current && current->next) {
        Node* temp = current->next;
        current->next = temp->next;
        if (temp->next) temp->next->prev = current;
        else tail = current;
        delete temp;
    }
}

void Dlist::deleteBefore(const string& target) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current && current->prev) {
        Node* temp = current->prev;
        current->prev = temp->prev;
        if (temp->prev) temp->prev->next = current;
        else head = current;
        delete temp;
    }
}

void Dlist::deleteValue(const string& value) {
    Node* current = head;
    while (current && current->text != value) current = current->next;
    if (current) {
        if (current->prev) current->prev->next = current->next;
        else head = current->next;
        if (current->next) current->next->prev = current->prev;
        else tail = current->prev;
        delete current;
    }
}

bool Dlist::find(const string& value) const {
    Node* current = head;
    while (current) {
        if (current->text == value) return true;
        current = current->next;
    }
    return false;
}

void Dlist::printForward() const {
    if (!head) {
        cout << "Dlist is empty\n";
        return;
    }
    Node* current = head;
    while (current) {
        cout << current->text << " ";
        current = current->next;
    }
    cout << "\n";
}

void Dlist::printBackward() const {
    if (!tail) {
        cout << "Dlist is empty\n";
        return;
    }
    Node* current = tail;
    while (current) {
        cout << current->text << " ";
        current = current->prev;
    }
    cout << "\n";
}

void Dlist::clear() {
    while (head) {
        deleteHead();
    }
}

void Dlist::serializeText(const string& filename) const {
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

void Dlist::deserializeText(const string& filename) {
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
        pushTail(val);
    }
}

void Dlist::serializeBinary(const string& filename) const {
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

void Dlist::deserializeBinary(const string& filename) {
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
        pushTail(val);
    }
}