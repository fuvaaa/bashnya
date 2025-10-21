package main

import (
	"fmt"
)

func main() {
	var number int

	fmt.Println("Ваше число")

	_, err := fmt.Scan(&number)
	if err != nil {
		fmt.Println("Ошибка ввода")
		return
	}

	if number >= 12307 {
		fmt.Printf("Введенное число %d", number)
		return
	}

	for number < 12307 {
		if number < 0 {
			number = -number
		} else if number%7 == 0 {
			number *= 39
		} else if number%9 == 0 {
			number = number*13 + 1
			continue
		} else {
			number = (number + 2) * 3
		}

		if number%13 == 0 && number%9 == 0 {
			fmt.Println("service error")
			return
		} else {
			number = number + 1
		}
	}

	fmt.Println("Результат:", number)
}
