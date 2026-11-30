#include "slist.h"
#include <iostream>
#include <fstream>

Slist::Slist() : head(nullptr) {}
Slist::~Slist() { clear(); }

void Slist::pushHead(const string& value) {
    Node* newNode = new Node{value, head};
    head = newNode;
}

void Slist::pushTail(const string& value) {
    if (!head) {
        pushHead(value);
        return;
    }
    Node* current = head;
    while (current->next) current = current->next;
    current->next = new Node{value, nullptr};
}

void Slist::pushAfter(const string& target, const string& value) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current) {
        current->next = new Node{value, current->next};
    }
}

void Slist::pushBefore(const string& target, const string& value) {
    if (!head) return;
    if (head->text == target) {
        pushHead(value);
        return;
    }
    Node* current = head;
    while (current->next && current->next->text != target) current = current->next;
    if (current->next) {
        current->next = new Node{value, current->next};
    }
}

void Slist::deleteHead() {
    if (!head) return;
    Node* temp = head;
    head = head->next;
    delete temp;
}

void Slist::deleteTail() {
    if (!head) return;
    if (!head->next) {
        deleteHead();
        return;
    }
    Node* current = head;
    while (current->next->next) current = current->next;
    delete current->next;
    current->next = nullptr;
}

void Slist::deleteAfter(const string& target) {
    Node* current = head;
    while (current && current->text != target) current = current->next;
    if (current && current->next) {
        Node* temp = current->next;
        current->next = temp->next;
        delete temp;
    }
}

void Slist::deleteBefore(const string& target) {
    if (!head || !head->next) return;
    if (head->next->text == target) {
        deleteHead();
        return;
    }
    Node* current = head;
    while (current->next->next && current->next->next->text != target) {
        current = current->next;
    }
    if (current->next->next) {
        Node* temp = current->next;
        current->next = temp->next;
        delete temp;
    }
}

void Slist::deleteValue(const string& value) {
    if (!head) return;
    if (head->text == value) {
        deleteHead();
        return;
    }
    Node* current = head;
    while (current->next && current->next->text != value) current = current->next;
    if (current->next) {
        Node* temp = current->next;
        current->next = temp->next;
        delete temp;
    }
}

bool Slist::find(const string& value) const {
    Node* current = head;
    while (current) {
        if (current->text == value) return true;
        current = current->next;
    }
    return false;
}

void Slist::print() const {
    if (!head) {
        cout << "Slist is empty\n";
        return;
    }
    Node* current = head;
    while (current) {
        cout << current->text << " ";
        current = current->next;
    }
    cout << "\n";
}

void Slist::clear() {
    while (head) {
        deleteHead();
    }
}

void Slist::serializeText(const string& filename) const {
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

void Slist::deserializeText(const string& filename) {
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

void Slist::serializeBinary(const string& filename) const {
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

void Slist::deserializeBinary(const string& filename) {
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