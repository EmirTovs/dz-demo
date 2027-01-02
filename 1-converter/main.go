package main

import (
	"fmt"
)

var rates = map[string]float64{
	"USD": 90.0,
	"EUR": 90.0 / 0.92,
	"RUB": 1.0,
}

func main() {
	fmt.Println("=== КАЛЬКУЛЯТОР ВАЛЮТ ===")

	// 1. Ввод исходной валюты
	from := getCurrency("Введите исходную валюту (USD/EUR/RUB): ", &rates)

	// 2. Ввод суммы
	amount := getAmount()

	// 3. Ввод целевой валюты
	var to string

	for {
		to = getCurrency("Введите целевую валюту (USD/EUR/RUB): ", &rates)

		if from != to {
			break
		}

		fmt.Println("Исходная и целевая валюты не должны совпадать!")
	}

	// 4. Расчет
	result, err := calculate(amount, from, to, &rates)

	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	// 5. Вывод результата
	fmt.Printf("%.2f %s = %.2f %s\n", amount, from, result, to)
}

// Проверка и ввод валюты
func getCurrency(message string, rates *map[string]float64) string {
	for {
		var currency string

		fmt.Print(message)
		fmt.Scan(&currency)

		if _, ok := (*rates)[currency]; ok {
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
func calculate(amount float64, from string, to string, rates *map[string]float64) (float64, error) {
	fromRate, ok := (*rates)[from]
	if !ok {
		return 0, fmt.Errorf("неизвестная исходная валюта: %s", from)
	}

	toRate, ok := (*rates)[to]
	if !ok {
		return 0, fmt.Errorf("неизвестная целевая валюта: %s", to)
	}

	result := amount * fromRate / toRate

	return result, nil
}