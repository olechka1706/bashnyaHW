package main

import (
	"fmt"
	"hw/deque"
	"hw/stack"
)

func main() {

	fmt.Println("Работа стека:")
	s := stack.NewStack()

	for i := 0; i < 4; i++ {
		s.Push(i)
		fmt.Printf("Добавлено: %d\n", i)
	}

	for i := 0; i < 4; i++ {
		elem, ok := s.Pop()
		if ok {
			fmt.Printf("Извлечено: %d\n", elem)
		}
	}

	fmt.Println("\nРабота двусторонней очереди:")
	d := deque.NewDeque(6)

	for i := 0; i < 6; i++ {
		if (i % 2) == 0 {
			d.PushFront(i)
			fmt.Printf("Добавлено слева: %d\n", i)
		} else {
			d.PushBack(i)
			fmt.Printf("Добавлено справа: %d\n", i)
		}

	}

	for i := 0; i < 6; i++ {
		elem, ok := d.PopFront()
		if ok {
			fmt.Printf("Извлечено слева: %d\n", elem)
		}
	}

}

