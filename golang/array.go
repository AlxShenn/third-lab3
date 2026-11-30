package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

type Array struct {
	data     []string
	size     int
	capacity int
}

func NewArray(cap int) *Array {
	return &Array{
		data:     make([]string, cap),
		size:     0,
		capacity: cap,
	}
}

func (a *Array) resize() {
	newCapacity := 4
	if a.capacity > 0 {
		newCapacity = a.capacity * 2
	}
	newData := make([]string, newCapacity)
	copy(newData, a.data[:a.size])
	a.data = newData
	a.capacity = newCapacity
}

func (a *Array) AddEnd(text string) {
	if a.size == a.capacity {
		a.resize()
	}
	a.data[a.size] = text
	a.size++
}

func (a *Array) AddIndex(text string, index int) {
	if index < 0 || index > a.size {
		return
	}
	if a.size == a.capacity {
		a.resize()
	}
	for i := a.size; i > index; i-- {
		a.data[i] = a.data[i-1]
	}
	a.data[index] = text
	a.size++
}

func (a *Array) Get(index int) string {
	if index < 0 || index >= a.size {
		return ""
	}
	return a.data[index]
}

func (a *Array) RemoveIndex(index int) {
	if index < 0 || index >= a.size {
		return
	}
	for i := index; i < a.size-1; i++ {
		a.data[i] = a.data[i+1]
	}
	a.size--
}

func (a *Array) Set(index int, text string) {
	if index < 0 || index >= a.size {
		return
	}
	a.data[index] = text
}

func (a *Array) Length() int {
	return a.size
}

func (a *Array) Print() {
	for i := 0; i < a.size; i++ {
		fmt.Printf("%s ", a.data[i])
	}
	fmt.Println()
}

func (a *Array) SerializeText(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	fmt.Fprintln(writer, a.size)
	for i := 0; i < a.size; i++ {
		fmt.Fprintln(writer, a.data[i])
	}
	writer.Flush()
}

func (a *Array) DeserializeText(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return
	}
	count, _ := strconv.Atoi(scanner.Text())

	a.data = make([]string, count)
	a.size = 0
	a.capacity = count

	for i := 0; i < count; i++ {
		if scanner.Scan() {
			a.AddEnd(scanner.Text())
		}
	}
}

func (a *Array) SerializeBinary(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	binary.Write(file, binary.LittleEndian, int64(a.size))
	for i := 0; i < a.size; i++ {
		binary.Write(file, binary.LittleEndian, int64(len(a.data[i])))
		file.WriteString(a.data[i])
	}
}

func (a *Array) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	var count int64
	binary.Read(file, binary.LittleEndian, &count)

	a.data = make([]string, count)
	a.size = 0
	a.capacity = int(count)

	for i := 0; i < int(count); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		a.AddEnd(string(buf))
	}
}
