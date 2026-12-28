package main

import (
	"fmt"
)

// non-decreasing order
func solve(nums []int) int {
	i, j := 0, 0 // two pointers
	for {	
		for j < len(nums) && nums[i] == nums[j] {
			j++
		}

		if j >= len(nums) || i >= len(nums) {
			break
		}

		i++
		nums[i] = nums[j]	
	}
	return i + 1
}

func main()  {
	fmt.Println("Leetcode #26: Remove Duplicates From Sorted Array")		
	input := []int{0,0,1,1,1,2,2,3,3,4}
	dups := solve(input)
	fmt.Printf("%d Unique Values\n%v", dups, input)
}
