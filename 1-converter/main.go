package main

import "fmt"


func main() {
	const USD float64 = 1
	const EUR float64 = 1.5
	const RUB float64 = 90
	const ResultUSTToEUR = USD / EUR
	const ResultUSTToRUB = USD / RUB
	const ResultEURToRUB = EUR / RUB

	fmt.Println("USD to EUR =", ResultUSTToEUR)
	fmt.Println("USD to RUB =", ResultUSTToRUB)
	fmt.Println("EUR to RUB =", ResultEURToRUB)
}