package main

import (
	"fmt"
)

/*
val = 3
3 2 2 3

*/

func solve(nums []int, val int) int {
	i, j := 0, 0
	n := len(nums)
	for {
		for j < n && nums[j] == val {
			j++	
		}

		if i >= n || j >= n {
			break
		}

		nums[i] = nums[j]
		if i != j {
			nums[j] = val
		}

		j++	
		i++
	}	

	return i
}

func main() {
	fmt.Println("Leetcode #27, Remove Element")
	nums := []int{0,1,2,2,3,0,4,2}
	val := 2
	ans := solve(nums, val)
	fmt.Printf("%d not equal\n%v", ans, nums)
}
