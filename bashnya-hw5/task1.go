package main

import (
	"fmt"
	"sync"
)

func calc(nums <-chan int, res *int, mutex *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range nums {
		mutex.Lock()
		*res += n * n
		mutex.Unlock()
	}

}

func main() {

	nums := make(chan int, 5)
	var res int = 0

	var wg sync.WaitGroup
	var mutex sync.Mutex

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go calc(nums, &res, &mutex, &wg)
	}

	nums <- 2
	nums <- 4
	nums <- 6
	nums <- 8
	nums <- 10

	close(nums)
	wg.Wait()

	fmt.Printf("Результат вычислений: %d", res)

}

