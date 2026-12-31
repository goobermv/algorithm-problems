package main

import "fmt"

func reverseArray(nums []int) {
	left := 0
	right := len(nums) - 1

	for left < right {
		nums[left], nums[right] = nums[right], nums[left]
		left++
		right--
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	reverseArray(nums)
	fmt.Println(nums)

	nums2 := []int{10, 20, 30, 40}
	reverseArray(nums2)
	fmt.Println(nums2)

	nums3 := []int{7}
	reverseArray(nums3)
	fmt.Println(nums3)

	nums4 := []int{}
	reverseArray(nums4)
	fmt.Println(nums4)
}
