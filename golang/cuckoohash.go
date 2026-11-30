package structures

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
)

type CuckooEntry[T comparable] struct {
	key      T
	occupied bool
}

type CuckooHash[T comparable] struct {
	table1   []CuckooEntry[T]
	table2   []CuckooEntry[T]
	capacity int
	size     int
}

func NewCuckooHash[T comparable](cap int) *CuckooHash[T] {
	return &CuckooHash[T]{
		table1:   make([]CuckooEntry[T], cap),
		table2:   make([]CuckooEntry[T], cap),
		capacity: cap,
		size:     0,
	}
}

func (c *CuckooHash[T]) hashHelper(key T, salt string, mod int) int {
	hasher := fnv.New32a()
	hasher.Write([]byte(fmt.Sprintf("%v%s", key, salt)))
	return int(hasher.Sum32()) % mod
}

func (c *CuckooHash[T]) hash1(key T) int { return c.hashHelper(key, "", c.capacity) }
func (c *CuckooHash[T]) hash2(key T) int { return c.hashHelper(key, "salt", c.capacity) }

func (c *CuckooHash[T]) rehash() {
	old1 := c.table1
	old2 := c.table2
	oldCap := c.capacity

	c.capacity *= 2
	c.table1 = make([]CuckooEntry[T], c.capacity)
	c.table2 = make([]CuckooEntry[T], c.capacity)
	c.size = 0

	for i := 0; i < oldCap; i++ {
		if old1[i].occupied {
			c.Add(old1[i].key)
		}
		if old2[i].occupied {
			c.Add(old2[i].key)
		}
	}
}

func (c *CuckooHash[T]) Add(key T) {
	if c.Contains(key) {
		return
	}

	currentKey := key
	for i := 0; i < 100; i++ {
		pos1 := c.hash1(currentKey)
		if !c.table1[pos1].occupied {
			c.table1[pos1] = CuckooEntry[T]{key: currentKey, occupied: true}
			c.size++
			return
		}
		// Выселяем
		currentKey, c.table1[pos1].key = c.table1[pos1].key, currentKey

		pos2 := c.hash2(currentKey)
		if !c.table2[pos2].occupied {
			c.table2[pos2] = CuckooEntry[T]{key: currentKey, occupied: true}
			c.size++
			return
		}
		currentKey, c.table2[pos2].key = c.table2[pos2].key, currentKey
	}
	c.rehash()
	c.Add(currentKey)
}

func (c *CuckooHash[T]) Contains(key T) bool {
	pos1 := c.hash1(key)
	if c.table1[pos1].occupied && c.table1[pos1].key == key {
		return true
	}
	pos2 := c.hash2(key)
	if c.table2[pos2].occupied && c.table2[pos2].key == key {
		return true
	}
	return false
}

func (c *CuckooHash[T]) SerializeText(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	var temp []T
	for i := 0; i < c.capacity; i++ {
		if c.table1[i].occupied {
			temp = append(temp, c.table1[i].key)
		}
		if c.table2[i].occupied {
			temp = append(temp, c.table2[i].key)
		}
	}

	fmt.Fprintln(writer, len(temp))
	for _, v := range temp {
		fmt.Fprintln(writer, v)
	}
	writer.Flush()
}

func (c *CuckooHash[T]) DeserializeText(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	c.table1 = make([]CuckooEntry[T], c.capacity)
	c.table2 = make([]CuckooEntry[T], c.capacity)
	c.size = 0

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return
	}
	count, _ := strconv.Atoi(scanner.Text())

	for i := 0; i < count; i++ {
		if scanner.Scan() {
			var val T
			fmt.Sscanf(scanner.Text(), "%v", &val)
			c.Add(val)
		}
	}
}

func (c *CuckooHash[T]) SerializeBinary(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	var temp []T
	for i := 0; i < c.capacity; i++ {
		if c.table1[i].occupied {
			temp = append(temp, c.table1[i].key)
		}
		if c.table2[i].occupied {
			temp = append(temp, c.table2[i].key)
		}
	}

	binary.Write(file, binary.LittleEndian, int64(len(temp)))
	for _, v := range temp {
		strVal := fmt.Sprintf("%v", v)
		binary.Write(file, binary.LittleEndian, int64(len(strVal)))
		file.WriteString(strVal)
	}
}

func (c *CuckooHash[T]) DeserializeBinary(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Couldn't open this file")
		return
	}
	defer file.Close()

	c.table1 = make([]CuckooEntry[T], c.capacity)
	c.table2 = make([]CuckooEntry[T], c.capacity)
	c.size = 0

	var count int64
	binary.Read(file, binary.LittleEndian, &count)

	for i := 0; i < int(count); i++ {
		var length int64
		binary.Read(file, binary.LittleEndian, &length)
		buf := make([]byte, length)
		file.Read(buf)
		var val T
		fmt.Sscanf(string(buf), "%v", &val)
		c.Add(val)
	}
}
