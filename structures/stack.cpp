#include "stack.h"
#include <fstream>

Stack::Stack() : head(nullptr) {}
Stack::~Stack() { clear(); }

void Stack::push(const string& value) {
    Node* newNode = new Node{value, head};
    head = newNode;
}

void Stack::pop(string& outValue) {
    if (head == nullptr) return;
    outValue = head->text;
    Node* temp = head;
    head = head->next;
    delete temp;
}

bool Stack::isEmpty() const { return head == nullptr; }

void Stack::print() const {
    if (!head) { cout << "Empty\n"; return; }
    Node* cur = head;
    while (cur) {
        cout << cur->text << " ";
        cur = cur->next;
    }
    cout << "\n";
}

void Stack::clear() {
    while (head) {
        Node* temp = head;
        head = head->next;
        delete temp;
    }
}

void Stack::serializeText(const string& filename) const {
    ofstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    size_t count = 0;
    for (Node* cur = head; cur; cur = cur->next) count++;
    
    file << count << "\n";
    for (Node* cur = head; cur; cur = cur->next) {
        file << cur->text << "\n";
    }
}

void Stack::deserializeText(const string& filename) {
    ifstream file(filename);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    clear();
    
    size_t count = 0;
    if (!(file >> count)) return;
    file.ignore();
    
    string* tempArr = new string[count];
    for (size_t i = 0; i < count; ++i) {
        getline(file, tempArr[i]);
    }
    for (int i = count - 1; i >= 0; --i) {
        push(tempArr[i]);
    }
    delete[] tempArr;
}

void Stack::serializeBinary(const string& filename) const {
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

void Stack::deserializeBinary(const string& filename) {
    ifstream file(filename, ios::binary);
    if (!file.is_open()) {
        cout << "Couldn't open this file" << endl;
        return;
    }
    
    clear();
    
    size_t count = 0;
    file.read((char*)&count, sizeof(count));
    
    string* tempArr = new string[count];
    for (size_t i = 0; i < count; ++i) {
        size_t len = 0;
        file.read((char*)&len, sizeof(len));
        string val(len, '\0');
        if (len > 0) file.read(&val[0], len);
        tempArr[i] = val;
    }
    for (int i = count - 1; i >= 0; --i) {
        push(tempArr[i]);
    }
    delete[] tempArr;
}