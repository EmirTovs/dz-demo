package main

import "fmt"


func main() {
	const USDToEUR = 0.92
	const USDToRUB = 90.0
	const EURToRUB = USDToRUB / USDToEUR

	fmt.Println("EUR to RUB =", EURToRUB)
}