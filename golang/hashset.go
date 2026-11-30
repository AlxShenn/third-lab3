package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
)

type hashNode[T comparable] struct {
	data T
	next *hashNode[T]
}

type HashSet[T comparable] struct {
	table    []*hashNode[T]
	capacity int
	size     int
}

func NewHashSet[T comparable](cap int) *HashSet[T] {
	return &HashSet[T]{
		table:    make([]*hashNode[T], cap),
		capacity: cap,
		size:     0,
	}
}

func (h *HashSet[T]) hash(key T) int {

	hasher := fnv.New32a()
	hasher.Write([]byte(fmt.Sprintf("%v", key)))
	return int(hasher.Sum32()) % h.capacity
}

func (h *HashSet[T]) Add(value T) {
	idx := h.hash(value)
	cur := h.table[idx]
	for cur != nil {
		if cur.data == value {
			return // Уже есть
		}
		cur = cur.next
	}
	// Добавляем в начало цепочки
	h.table[idx] = &hashNode[T]{data: value, next: h.table[idx]}
	h.size++
}

func (h *HashSet[T]) Remove(value T) bool {
	idx := h.hash(value)
	cur := h.table[idx]
	var prev *hashNode[T]
	for cur != nil {
		if cur.data == value {
			if prev != nil {
				prev.next = cur.next
			} else {
				h.table[idx] = cur.next
			}
			h.size--
			return true
		}
		prev = cur
		cur = cur.next
	}
	return false
}

func (h *HashSet[T]) Contains(value T) bool {
	idx := h.hash(value)
	cur := h.table[idx]
	for cur != nil {
		if cur.data == value {
			return true
		}
		cur = cur.next
	}
	return false
}

func (h *HashSet[T]) GetSize() int {
	return h.size
}

func (h *HashSet[T]) GetAll() []T {
	result := make([]T, 0, h.size)
	for i := 0; i < h.capacity; i++ {
		cur := h.table[i]
		for cur != nil {
			result = append(result, cur.data)
			cur = cur.next
		}
	}
	return result
}

func (h *HashSet[T]) Clear() {
	for i := 0; i < h.capacity; i++ {
		h.table[i] = nil
	}
	h.size = 0
}

func (h *HashSet[T]) SerializeText(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	fmt.Fprintln(writer, h.size)
	for i := 0; i < h.capacity; i++ {
		cur := h.table[i]
		for cur != nil {
			fmt.Fprintln(writer, cur.data)
			cur = cur.next
		}
	}
	writer.Flush()
}

func (h *HashSet[T]) DeserializeText(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	h.Clear()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return
	}
	count, _ := strconv.Atoi(scanner.Text())

	for i := 0; i < count; i++ {
		if scanner.Scan() {
			var val T
			fmt.Sscanf(scanner.Text(), "%v", &val)
			h.Add(val)
		}
	}
}

func (h *HashSet[T]) SerializeBinary(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	binary.Write(file, binary.LittleEndian, int64(h.capacity))
	binary.Write(file, binary.LittleEndian, int64(h.size))

	for i := 0; i < h.capacity; i++ {
		cur := h.table[i]
		for cur != nil {
			strVal := fmt.Sprintf("%v", cur.data)
			binary.Write(file, binary.LittleEndian, int64(len(strVal)))
			file.WriteString(strVal)
			cur = cur.next
		}
	}
}

func (h *HashSet[T]) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	h.Clear()
	var cap, size int64
	binary.Read(file, binary.LittleEndian, &cap)
	binary.Read(file, binary.LittleEndian, &size)

	for i := 0; i < int(size); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		var val T
		fmt.Sscanf(string(buf), "%v", &val)
		h.Add(val)
	}
}
