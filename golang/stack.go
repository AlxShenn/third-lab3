package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

type StackNode struct {
	text string
	next *StackNode
}

type Stack struct {
	head *StackNode
}

func NewStack() *Stack {
	return &Stack{head: nil}
}

func (s *Stack) Push(value string) {
	s.head = &StackNode{text: value, next: s.head}
}

func (s *Stack) Pop(outValue *string) bool {
	if s.head == nil {
		return false
	}
	*outValue = s.head.text
	s.head = s.head.next
	return true
}

func (s *Stack) IsEmpty() bool {
	return s.head == nil
}

func (s *Stack) Print() {
	if s.head == nil {
		fmt.Println("Empty")
		return
	}
	current := s.head
	for current != nil {
		fmt.Printf("%s ", current.text)
		current = current.next
	}
	fmt.Println()
}

func (s *Stack) Clear() {
	s.head = nil
}

func (s *Stack) SerializeText(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	var temp []string
	cur := s.head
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

func (s *Stack) DeserializeText(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	s.Clear()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return
	}
	count, _ := strconv.Atoi(scanner.Text())

	var temp []string
	for i := 0; i < count; i++ {
		if scanner.Scan() {
			temp = append(temp, scanner.Text())
		}
	}

	// Загружаем в стек в обратном порядке
	for i := len(temp) - 1; i >= 0; i-- {
		s.Push(temp[i])
	}
}

func (s *Stack) SerializeBinary(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	var temp []string
	cur := s.head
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

func (s *Stack) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	s.Clear()
	var count int64
	binary.Read(file, binary.LittleEndian, &count)

	var temp []string
	for i := 0; i < int(count); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		temp = append(temp, string(buf))
	}

	for i := len(temp) - 1; i >= 0; i-- {
		s.Push(temp[i])
	}
}
