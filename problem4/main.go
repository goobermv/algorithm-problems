package main

import "fmt"

func factorial(n int) int {
	num := 1

	for n != 0 {
		num *= n
		n -= 1
	}

	return num
}

func main() {
	fmt.Println(factorial(0))
	fmt.Println(factorial(1))
	fmt.Println(factorial(3))
	fmt.Println(factorial(5))
	fmt.Println(factorial(6))
}
