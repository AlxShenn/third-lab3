#pragma once
#include <string>

using namespace std;

class Queue {
private:
    struct Node {
        string text;
        Node* next;
    };
    Node* head;
    Node* tail;

public:
    Queue();
    ~Queue();

    void push(const string& value);
    void pop();
    bool isEmpty() const;
    void print() const;
    void clear();

    void serializeText(const string& filename) const;
    void deserializeText(const string& filename);
    void serializeBinary(const string& filename) const;
    void deserializeBinary(const string& filename);
};