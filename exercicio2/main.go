package main

import (
	"fmt"
)

func media(n1, n2, n3 float64) float64 {
	return (n1 + n2 + n3) / 3.0
}

func main() {
	var n1, n2, n3 float64

	fmt.Print("Digite a primeira nota: ")
	fmt.Scan(&n1)
	fmt.Print("Digite a segunda nota: ")
	fmt.Scan(&n2)
	fmt.Print("Digite a terceira nota: ")
	fmt.Scan(&n3)

	m := media(n1, n2, n3)
	fmt.Printf("Média: %.2f\n", m)

	if m >= 7.0 {
		fmt.Println("Situação: Aprovado")
	} else if m >= 5.0 {
		fmt.Println("Situação: Recuperação")
	} else {
		fmt.Println("Situação: Reprovado")
	}
}
