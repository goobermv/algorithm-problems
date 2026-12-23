package main

import "fmt"

func reverseNumber(n int) int {
	reversed := 0

	for n != 0 {
		reversed = reversed*10 + n%10
		n /= 10
	}

	return reversed
}

func main() {
	fmt.Println(reverseNumber(123))
	fmt.Println(reverseNumber(4567))
	fmt.Println(reverseNumber(100))
	fmt.Println(reverseNumber(9))
	fmt.Println(reverseNumber(0))
}
