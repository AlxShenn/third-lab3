#pragma once

#include <string>
#include <iostream>

using namespace std;

class Stack {
private:
    struct Node {
        string text;
        Node* next;
    };
    Node* head;

public:
    Stack();
    ~Stack();
    void push(const string& value);
    void pop(string& outValue);
    bool isEmpty() const;
    void print() const;
    void clear();

    void serializeText(const string& filename) const;
    void deserializeText(const string& filename);
    void serializeBinary(const string& filename) const;
    void deserializeBinary(const string& filename);
};