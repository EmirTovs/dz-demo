package main

import (
	"errors"
	"fmt"
)

const USDToEUR = 0.92
const USDToRUB = 90.0
const EURToRUB = USDToRUB / USDToEUR

func main() {
	fmt.Println("=== КАЛЬКУЛЯТОР ВАЛЮТ ===")

	// 1. Ввод исходной валюты
	from := getCurrency("Введите исходную валюту (USD/EUR/RUB): ")

	// 2. Ввод суммы
	amount := getAmount()

	// 3. Ввод целевой валюты
	var to string

	for {
		to = getCurrency("Введите целевую валюту (USD/EUR/RUB): ")

		if from != to {
			break
		}

		fmt.Println("Исходная и целевая валюты не должны совпадать!")
	}

	// 4. Расчет
	result, err := calculate(amount, from, to)

	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	// 5. Вывод результата
	fmt.Printf("%.2f %s = %.2f %s\n", amount, from, result, to)
}

// Проверка и ввод валюты
func getCurrency(message string) string {
	for {
		var currency string

		fmt.Print(message)
		fmt.Scan(&currency)

		if currency == "USD" || currency == "EUR" || currency == "RUB" {
			return currency
		}

		fmt.Println("Некорректная валюта. Доступны: USD, EUR, RUB")
	}
}

// Проверка и ввод числа
func getAmount() float64 {
	for {
		var amount float64

		fmt.Print("Введите сумму: ")

		_, err := fmt.Scan(&amount)

		if err != nil {
			fmt.Println("Ошибка: введите число!")
			continue
		}

		if amount <= 0 {
			fmt.Println("Сумма должна быть больше нуля!")
			continue
		}

		return amount
	}
}

// Конвертация валют
func calculate(amount float64, from string, to string) (float64, error) {
	var result float64

	switch from {
	case "USD":
		switch to {
		case "EUR":
			result = amount * USDToEUR
		case "RUB":
			result = amount * USDToRUB
		}

	case "EUR":
		switch to {
		case "USD":
			result = amount / USDToEUR
		case "RUB":
			result = amount * EURToRUB
		}

	case "RUB":
		switch to {
		case "USD":
			result = amount / USDToRUB
		case "EUR":
			result = amount / EURToRUB
		}

	default:
		return 0, errors.New("неизвестная исходная валюта")
	}

	if result == 0 {
		return 0, errors.New("неизвестная целевая валюта")
	}

	return result, nil
}
