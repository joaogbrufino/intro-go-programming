package main

import (
	"fmt"
)

func somar(a, b float64) float64 {
	return a + b
}

func subtrair(a, b float64) float64 {
	return a - b
}

func multiplicar(a, b float64) float64 {
	return a * b
}

func dividir(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func main() {
	var a, b float64
	var op string

	fmt.Print("Digite o primeiro número: ")
	fmt.Scan(&a)
	fmt.Print("Digite o segundo número: ")
	fmt.Scan(&b)
	fmt.Print("Digite a operação (+, -, *, /): ")
	fmt.Scan(&op)

	var resultado float64
	switch op {
	case "+":
		resultado = somar(a, b)
		fmt.Printf("Resultado: %.2f\n", resultado)
	case "-":
		resultado = subtrair(a, b)
		fmt.Printf("Resultado: %.2f\n", resultado)
	case "*":
		resultado = multiplicar(a, b)
		fmt.Printf("Resultado: %.2f\n", resultado)
	case "/":
		res, ok := dividir(a, b)
		if !ok {
			fmt.Println("Não é possível dividir por zero.")
			return
		}
		resultado = res
		fmt.Printf("Resultado: %.2f\n", resultado)
	default:
		fmt.Println("Operação inválida.")
	}
}
