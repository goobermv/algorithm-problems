package main

import "fmt"

func maxOfThree(a, b, c int) int {
	var max int

	if a >= b && a >= c {
		max = a
	} else if b >= a && b >= c {
		max = b
	} else {
		max = c
	}

	return max
}

func main() {
	fmt.Println(maxOfThree(3, 7, 5))
	fmt.Println(maxOfThree(10, 2, 8))
	fmt.Println(maxOfThree(-5, -2, -9))
	fmt.Println(maxOfThree(4, 4, 2))
}
