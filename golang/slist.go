package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

type SlistNode struct {
	text string
	next *SlistNode
}

type Slist struct {
	head *SlistNode
}

func NewSlist() *Slist {
	return &Slist{head: nil}
}

func (s *Slist) PushHead(value string) {
	s.head = &SlistNode{text: value, next: s.head}
}

func (s *Slist) PushTail(value string) {
	newNode := &SlistNode{text: value, next: nil}
	if s.head == nil {
		s.head = newNode
		return
	}
	current := s.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

func (s *Slist) PushAfter(target, value string) {
	current := s.head
	for current != nil && current.text != target {
		current = current.next
	}
	if current != nil {
		current.next = &SlistNode{text: value, next: current.next}
	}
}

func (s *Slist) PushBefore(target, value string) {
	if s.head == nil {
		return
	}
	if s.head.text == target {
		s.PushHead(value)
		return
	}
	current := s.head
	for current.next != nil && current.next.text != target {
		current = current.next
	}
	if current.next != nil {
		current.next = &SlistNode{text: value, next: current.next}
	}
}

func (s *Slist) DeleteHead() {
	if s.head == nil {
		return
	}
	s.head = s.head.next
}

func (s *Slist) DeleteTail() {
	if s.head == nil {
		return
	}
	if s.head.next == nil {
		s.head = nil
		return
	}
	current := s.head
	for current.next.next != nil {
		current = current.next
	}
	current.next = nil
}

func (s *Slist) DeleteAfter(target string) {
	current := s.head
	for current != nil && current.text != target {
		current = current.next
	}
	if current != nil && current.next != nil {
		current.next = current.next.next
	}
}

func (s *Slist) DeleteBefore(target string) {
	if s.head == nil || s.head.next == nil {
		return
	}
	if s.head.next.text == target {
		s.head = s.head.next
		return
	}
	current := s.head
	for current.next.next != nil && current.next.next.text != target {
		current = current.next
	}
	if current.next.next != nil {
		current.next = current.next.next
	}
}

func (s *Slist) DeleteValue(value string) {
	if s.head == nil {
		return
	}
	if s.head.text == value {
		s.head = s.head.next
		return
	}
	current := s.head
	for current.next != nil && current.next.text != value {
		current = current.next
	}
	if current.next != nil {
		current.next = current.next.next
	}
}

func (s *Slist) Find(value string) bool {
	current := s.head
	for current != nil {
		if current.text == value {
			return true
		}
		current = current.next
	}
	return false
}

func (s *Slist) Print() {
	current := s.head
	for current != nil {
		fmt.Printf("%s ", current.text)
		current = current.next
	}
	fmt.Println()
}

func (s *Slist) Clear() {
	s.head = nil
}

func (s *Slist) SerializeText(filename string) {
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

func (s *Slist) DeserializeText(filename string) {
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

	for i := 0; i < count; i++ {
		if scanner.Scan() {
			s.PushTail(scanner.Text())
		}
	}
}

func (s *Slist) SerializeBinary(filename string) {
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

func (s *Slist) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	s.Clear()
	var count int64
	binary.Read(file, binary.LittleEndian, &count)

	for i := 0; i < int(count); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		s.PushTail(string(buf))
	}
}
