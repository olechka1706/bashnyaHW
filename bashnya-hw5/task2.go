package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func worker(ctx context.Context, mainchan <-chan interface{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			/*
				Наверно в канале могут остаться данные, но смотря на строчку
				"реализовать корректный выход горутин через контекст", подумала что надо так
			*/
			return
		case data, open := <-mainchan:
			if !open {
				return
			}
			fmt.Printf("Обработаны данные: %v\n", data)
		}
	}
}

func main() {

	var n int
	fmt.Print("Введите количество воркеров: ")
	fmt.Fscan(os.Stdin, &n)

	mainchan := make(chan interface{})

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		exit := make(chan os.Signal, 1)
		signal.Notify(exit, os.Interrupt, syscall.SIGTERM)
		<-exit
		cancel()
	}()

	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go worker(ctx, mainchan, &wg)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(mainchan)

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				fmt.Println("Программа завершается...")
				return
			case <-ticker.C:
				mainchan <- rand.Float32()
			}
		}
	}()

	wg.Wait()
	fmt.Println("Программа завершилась.")
}

