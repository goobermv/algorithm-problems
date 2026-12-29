package main

import "fmt"

func findMax(nums []int) int {
	maxNum := nums[0]
	for i := range nums {
		if nums[i] >= maxNum {
			maxNum = nums[i]
		}
	}

	return maxNum
}

func main() {
	fmt.Println(findMax([]int{1, 5, 3, 9, 2}))
	fmt.Println(findMax([]int{-5, -2, -10}))
	fmt.Println(findMax([]int{7}))
	fmt.Println(findMax([]int{10, 10, 10}))
}
