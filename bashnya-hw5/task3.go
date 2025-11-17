package main

import (
	"fmt"
	"sync"
)

type Data struct {
	lst   map[string]string
	mutex sync.Mutex
}

type Student struct {
	name string
	age  string
}

func (data *Data) Write(key string, val string, wg *sync.WaitGroup) {
	defer wg.Done()
	data.mutex.Lock()
	data.lst[key] = val
	data.mutex.Unlock()
}
func main() {
	var students = []Student{
		{
			name: "Olya",
			age:  "19",
		},
		{
			name: "Vika",
			age:  "21",
		},
		{
			name: "Tom",
			age:  "18",
		},
		{
			name: "Alice",
			age:  "22",
		},
	}

	var wg sync.WaitGroup

	studentsList := Data{
		lst:   make(map[string]string),
		mutex: sync.Mutex{},
	}

	for _, student := range students {
		wg.Add(1)
		go studentsList.Write(student.name, student.age, &wg)
	}

	wg.Wait()
	fmt.Println("Итоговая map:", studentsList.lst)
}

