package main

import "fmt"

func countEven(nums []int) int {
	var evenSum int

	for _, sum := range nums {
		if sum%2 == 0 {
			evenSum++
		}
	}

	return evenSum
}

func main() {
	fmt.Println(countEven([]int{1, 2, 3, 4, 5, 6}))
	fmt.Println(countEven([]int{1, 3, 5, 7}))
	fmt.Println(countEven([]int{2, 4, 6, 8}))
	fmt.Println(countEven([]int{-2, -3, 0, 5}))
	fmt.Println(countEven([]int{}))
}
