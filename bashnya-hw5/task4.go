package main

import (
	"fmt"
	"sync"
)

func main() {
	numsChan := make(chan int)
	res := make(chan int)

	var wg sync.WaitGroup

	numsArr := []int{1, 87, 6, 12, 10, 8, 14, 7}

	wg.Add(1)
	go writer(numsArr, numsChan, &wg)

	wg.Add(1)
	go worker(numsChan, res, &wg)

	wg.Add(1)
	go printer(res, &wg)

	wg.Wait()
}

func writer(input []int, nums chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(nums)

	for _, x := range input {
		nums <- x
	}
}

func worker(nums chan int, res chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for x := range nums {
		res <- x * 2
	}
	close(res)
}

func printer(res chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for x := range res {
		fmt.Printf("Получено: %d\n", x)
	}
}

