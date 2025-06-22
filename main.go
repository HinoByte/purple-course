package main

func main() {
	const USD_to_EUR = 0.87
	const USD_to_RUB = 75.68
	const EUR_to_RUB = USD_to_RUB / USD_to_EUR
	println("Курс валют:")
	println("USD to EUR:", USD_to_EUR)
	println("UDT to RUB:", USD_to_RUB)
	println("EUR to RUB:,", EUR_to_RUB)
}
