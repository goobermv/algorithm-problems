package main

import "fmt"

func sumArray(nums []int) int {
	var sum int

	for i := range nums {
		sum += nums[i]
	}

	return sum
}

func main() {
	fmt.Println(sumArray([]int{1, 2, 3, 4, 5}))
	fmt.Println(sumArray([]int{-1, -2, -3}))
	fmt.Println(sumArray([]int{10}))
	fmt.Println(sumArray([]int{}))
	fmt.Println(sumArray([]int{5, -5, 10}))
}
