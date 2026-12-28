package main

import "fmt"

func solve(nums []int) {
	i := 0
	for j, val := range nums {
		if val == 0 {
			continue
		}

		if i != j {
			nums[i] = val
			nums[j] = 0
		}

		i++
	}
}

func main() {
	fmt.Println("Leetcode #283, Move Zeroes")
	input := []int{0}
	solve(input)
	fmt.Printf("Organized:\n%+v", input)
}
