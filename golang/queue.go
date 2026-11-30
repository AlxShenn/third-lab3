package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

type QueueNode struct {
	text string
	next *QueueNode
}

type Queue struct {
	head *QueueNode
	tail *QueueNode
}

func NewQueue() *Queue {
	return &Queue{head: nil, tail: nil}
}

func (q *Queue) Push(value string) {
	newNode := &QueueNode{text: value, next: nil}
	if q.tail == nil {
		q.head = newNode
		q.tail = newNode
		return
	}
	q.tail.next = newNode
	q.tail = newNode
}

func (q *Queue) Pop(outValue *string) bool {
	if q.IsEmpty() {
		return false
	}
	*outValue = q.head.text
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	return true
}

func (q *Queue) IsEmpty() bool {
	return q.head == nil
}

func (q *Queue) Print() {
	if q.IsEmpty() {
		return
	}
	current := q.head
	for current != nil {
		fmt.Printf("%s", current.text)
		if current.next != nil {
			fmt.Print(" -> ")
		}
		current = current.next
	}
	fmt.Println()
}

func (q *Queue) Clear() {
	q.head = nil
	q.tail = nil
}

func (q *Queue) SerializeText(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	var temp []string
	cur := q.head
	for cur != nil {
		temp = append(temp, cur.text)
		cur = cur.next
	}

	fmt.Fprintln(writer, len(temp))
	for _, v := range temp {
		fmt.Fprintln(writer, v)
	}
	writer.Flush()
}

func (q *Queue) DeserializeText(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	q.Clear()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return
	}
	count, _ := strconv.Atoi(scanner.Text())

	for i := 0; i < count; i++ {
		if scanner.Scan() {
			q.Push(scanner.Text())
		}
	}
}

func (q *Queue) SerializeBinary(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	var temp []string
	cur := q.head
	for cur != nil {
		temp = append(temp, cur.text)
		cur = cur.next
	}

	binary.Write(file, binary.LittleEndian, int64(len(temp)))
	for _, v := range temp {
		binary.Write(file, binary.LittleEndian, int64(len(v)))
		file.WriteString(v)
	}
}

func (q *Queue) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	q.Clear()
	var count int64
	binary.Read(file, binary.LittleEndian, &count)

	for i := 0; i < int(count); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		q.Push(string(buf))
	}
}
