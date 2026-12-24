package main

import "fmt"

func isPrime(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i <= n/i; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isPrime(2))
	fmt.Println(isPrime(3))
	fmt.Println(isPrime(4))
	fmt.Println(isPrime(7))
	fmt.Println(isPrime(9))
	fmt.Println(isPrime(1))
	fmt.Println(isPrime(0))
	fmt.Println(isPrime(-5))
}
