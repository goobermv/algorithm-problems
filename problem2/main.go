package main

import "fmt"

func isEven(n int) bool {
	if n%2 == 0 {
		return true
	} else {
		return false
	}
}

func main() {
	fmt.Println(isEven(2))
	fmt.Println(isEven(5))
	fmt.Println(isEven(0))
	fmt.Println(isEven(-4))
}
