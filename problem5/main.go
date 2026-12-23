package main

import "fmt"

func sumToN(n int) int {
	num := 0

	for i := 1; i <= n; i++ {
		num += i
	}

	return num
}

func main() {
	fmt.Println(sumToN(0))
	fmt.Println(sumToN(1))
	fmt.Println(sumToN(3))
	fmt.Println(sumToN(5))
	fmt.Println(sumToN(10))
}
