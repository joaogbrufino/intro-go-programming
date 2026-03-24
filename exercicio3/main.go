package main

import (
	"fmt"
)

func soma(nums [5]int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func maior(nums [5]int) int {
	m := nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] > m {
			m = nums[i]
		}
	}
	return m
}

func contarPares(nums [5]int) int {
	c := 0
	for _, n := range nums {
		if n%2 == 0 {
			c++
		}
	}
	return c
}

func main() {
	var nums [5]int

	for i := 0; i < 5; i++ {
		fmt.Printf("Digite o número %d: ", i+1)
		fmt.Scan(&nums[i])
	}

	fmt.Print("Números digitados: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d", nums[i])
		if i < 4 {
			fmt.Print(", ")
		}
	}
	fmt.Println()

	fmt.Println("Soma:", soma(nums))
	fmt.Println("Maior número:", maior(nums))
	fmt.Println("Quantidade de pares:", contarPares(nums))
}
