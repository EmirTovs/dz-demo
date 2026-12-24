package main

import "fmt"


func main() {
	const USDToEUR = 0.92
	const USDToRUB = 90.0
	const EURToRUB = USDToRUB / USDToEUR

	fmt.Println("EUR to RUB =", EURToRUB)
	getUserInput()
}

func getUserInput() float64 {
	var amout float64
	fmt.Print("Введите сумму: ")
	fmt.Scan(&amout)
	return amout
}

func calculate(amount float64, fromCurrency string, toCurrency string) { }