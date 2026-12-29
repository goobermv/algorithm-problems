package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	fmt.Println(gcd(12, 8))
	fmt.Println(gcd(15, 5))
	fmt.Println(gcd(7, 3))
	fmt.Println(gcd(100, 25))
	fmt.Println(gcd(18, 12))
	fmt.Println(gcd(21, 14))
}
