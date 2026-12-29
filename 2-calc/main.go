package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите операцию (AVG, SUM, MED): ")
	operation, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Ошибка чтения операции:", err)
		return
	}

	operation = strings.ToUpper(strings.TrimSpace(operation))

	switch operation {
	case "AVG", "SUM", "MED":
		// Операция корректная
	default:
		fmt.Println("Неизвестная операция")
		return
	}

	fmt.Print("Введите числа через запятую: ")
	input, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Ошибка чтения чисел:", err)
		return
	}

	input = strings.TrimSpace(input)

	items := strings.Split(input, ",")

	var numbers []float64

	for _, item := range items {
		num, err := strconv.ParseFloat(strings.TrimSpace(item), 64)

		if err != nil {
			fmt.Println("Ошибка: введено некорректное число")
			return
		}

		numbers = append(numbers, num)
	}

	if len(numbers) == 0 {
		fmt.Println("Необходимо ввести хотя бы одно число")
		return
	}

	var result float64

	switch operation {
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
	}

	fmt.Println("Результат:", result)
}