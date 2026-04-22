package main

import "fmt"

const ebulicaoC float32 = 100.0

func main() {
	tempC := ebulicaoC
	tempK := tempC + 273.15

	fmt.Printf("A temperatura de ebulição da água em Kelvin é de %.2f K enquanto em Celsius a temperatura é de %.2f °C\n", tempK, tempC)
}
