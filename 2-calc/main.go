package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {
	var operation string
	var input string

	fmt.Print("Введите операцию (AVG, SUM, MED): ")
	fmt.Scan(&operation)

	fmt.Print("Введите числа через запятую: ")
	fmt.Scan(&input)

	// Разбиваем строку по запятым
	items := strings.Split(input, ",")

	var numbers []float64

	// Преобразуем строки в числа
	for _, item := range items {
		num, err := strconv.ParseFloat(strings.TrimSpace(item), 64)

		if err != nil {
			fmt.Println("Ошибка: введено некорректное число")
			return
		}

		numbers = append(numbers, num)
	}

	var result float64

	switch strings.ToUpper(operation) {
	case "SUM":
		for _, num := range numbers {
			result += num
		}

	case "AVG":
		for _, num := range numbers {
			result += num
		}
		result /= float64(len(numbers))

	case "MED":
		sort.Float64s(numbers)

		middle := len(numbers) / 2

		if len(numbers)%2 == 0 {
			result = (numbers[middle-1] + numbers[middle]) / 2
		} else {
			result = numbers[middle]
		}

	default:
		fmt.Println("Неизвестная операция")
		return
	}

	fmt.Println("Результат:", result)
}