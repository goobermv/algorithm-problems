package main

import "fmt"

func fibonacci(n int) int {
	if n == 0 || n == 1 {
		return n
	}

	num1 := 0
	num2 := 1

	for i := 2; i < n; i++ {
		num := num2
		num2 += num1
		num1 = num
	}

	return num1 + num2
}

func main() {
	fmt.Println(fibonacci(0))
	fmt.Println(fibonacci(1))
	fmt.Println(fibonacci(2))
	fmt.Println(fibonacci(3))
	fmt.Println(fibonacci(5))
	fmt.Println(fibonacci(7))
	fmt.Println(fibonacci(10))
}
