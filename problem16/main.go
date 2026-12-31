package main

import "fmt"

func findSecondMax(nums []int) int {
	max := nums[0]
	max2 := nums[0]

	for i := 1; i < len(nums); i++ {
		if nums[i] > max {
			max2 = max
			max = nums[i]
		}

		if max2 == max && nums[i] < max {
			max2 = nums[i]
		}

		if nums[i] > max2 && nums[i] < max {
			max2 = nums[i]
		}
	}

	return max2
}

func main() {
	fmt.Println(findSecondMax([]int{10, 5, 8, 10, 3}))
	fmt.Println(findSecondMax([]int{1, 2, 3, 4, 5}))
	fmt.Println(findSecondMax([]int{-5, -2, -10}))
	fmt.Println(findSecondMax([]int{7, 7, 7, 3}))
	fmt.Println(findSecondMax([]int{10, 10, 9, 9}))
	fmt.Println(findSecondMax([]int{-10, -20, -30}))
}
