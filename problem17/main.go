package main

import (
	"fmt"
)

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	index := 1

	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[index-1] {
			nums[index] = nums[i]
			index++
		}
	}

	return index
}

func main() {
	nums := []int{1, 1, 2}
	k := removeDuplicates(nums)
	fmt.Println(k)
	fmt.Println(nums[:k])

	nums2 := []int{0, 0, 1, 1, 2, 2, 3}
	k2 := removeDuplicates(nums2)
	fmt.Println(k2)
	fmt.Println(nums2[:k2])

	nums3 := []int{1, 2, 3, 4}
	k3 := removeDuplicates(nums3)
	fmt.Println(k3)
	fmt.Println(nums3[:k3])

	nums4 := []int{5, 5, 5, 5}
	k4 := removeDuplicates(nums4)
	fmt.Println(k4)
	fmt.Println(nums4[:k4])
}
