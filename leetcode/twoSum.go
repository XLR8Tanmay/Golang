package leetcode

import "fmt"

func TwoSum(nums []int, target int) []int {
	values := make(map[int]int)
	arr := make([]int, 2)
	for i := range len(nums) {
		complement := target - nums[i]
		key, exists := values[complement]
		if exists {
			arr[0] = key
			arr[1] = i
			break
		}
		values[nums[i]] = i
	}
	fmt.Println("Two sum solution is:", arr)
	return arr
}
