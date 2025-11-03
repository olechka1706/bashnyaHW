package main

import (
	"fmt"
	"strconv"
)

func main() {

	var num int
	var s string

	for {
		fmt.Print("Введите целое число: ")
		_, err := fmt.Scan(&s)
		num, err = strconv.Atoi(s)
		if err != nil {
			fmt.Println("Следуйте, пожалуйста, инструкциям.")
		} else if num >= 12307 {
			fmt.Println("Ух ты! Какое больше число! Попробуйте выбрать число поменьше.")
		} else {
			break
		}
	}

	for num < 12307 {
		if num < 0 {
			num *= -1
		} else if num%7 == 0 {
			num *= 39
		} else if num%9 == 0 {
			num *= 13
			num += 1
			continue
		} else {
			num += 2
			num *= 3
		}

		if (num%13 == 0) && (num%9 == 0) {
			fmt.Println("service error")
			return
		} else {
			num += 1
		}
	}

	fmt.Printf("Теперь у вас есть число: %d\n", num)

}

