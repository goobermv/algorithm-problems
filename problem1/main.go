package main

import "fmt"

func sum(a int, b int) int {
	return a + b
}

func main() {
	fmt.Println(sum(2, 3))
	fmt.Println(sum(10, 5))
	fmt.Println(sum(-2, 7))
}
