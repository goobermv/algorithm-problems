package main

import "fmt"

func findMin(nums []int) int {
	minNum := nums[0]
	for i := range nums {
		if nums[i] < minNum {
			minNum = nums[i]
		}
	}

	return minNum
}

func main() {
	fmt.Println(findMin([]int{1, 5, 3, 9, 2}))
	fmt.Println(findMin([]int{-5, -2, -10}))
	fmt.Println(findMin([]int{7}))
	fmt.Println(findMin([]int{10, 10, 10}))
}
