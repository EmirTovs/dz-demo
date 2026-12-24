package main

import "fmt"


func main() {
	currentVal()
}

func currentVal() {
	const USDToEUR = 0.92
	const USDToRUB = 90.0
	const EURToRUB = USDToRUB / USDToEUR

	fmt.Println("EUR to RUB =", EURToRUB)

}

func fixVal(i float64, val1 float64, val2 float64) {
	
}