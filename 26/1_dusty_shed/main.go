package main

import (
	"aoc/utils"
	"fmt"
	"math"
	"strconv"
)

func partOne(data string) int {
	lines := utils.LineParse(data)
	// 1. Iterate through list, add each number to map and raise a count
	my_map := map[string]int{}
	a, b, c := -1, -1, -1
	a_str, b_str, c_str := "", "", ""
	for _, line := range lines {
		fmt.Println(line)
		my_map[line]++

		// 2. When count is raised, compare to three vars (a, b, c) for running max (think of finding one max for a list)
		cur_val := my_map[line]
		if cur_val > c && cur_val > b && cur_val > a {
			a = cur_val
			a_str = line
		} else if cur_val > c && cur_val > b {
			b = cur_val
			b_str = line
		} else if cur_val > c {
			c = cur_val
			c_str = line
		}

	}
	fmt.Printf("%s: %d, %s: %d, %s: %d\n", a_str, a, b_str, b, c_str, c)

	// 3. By the end a, b, and c should all refer to the three most common elements; multiply and return
	a_num, _ := strconv.Atoi(a_str)
	b_num, _ := strconv.Atoi(b_str)
	c_num, _ := strconv.Atoi(c_str)

	return a_num * b_num * c_num
}

func partTwo(data string) int {
	lines := utils.LineParse(data)

	myMap := map[string]int{}
	for _, line := range lines {
		myMap[line]++
	}

	a, b, c := math.MaxInt, math.MaxInt, math.MaxInt
	a_str, b_str, c_str := "", "", ""

	for key, value := range myMap {
		// fmt.Println(key, value)
		if value < a && value < b && value < c {
			b = a
			b_str = a_str

			a = value
			a_str = key
		} else if value < b && value < c {
			c = b
			c_str = b_str

			b = value
			b_str = key
		} else if value < c {
			c = value
			c_str = key
		}
	}

	fmt.Println(a_str, b_str, c_str)
	a_num, _ := strconv.Atoi(a_str)
	b_num, _ := strconv.Atoi(b_str)
	c_num, _ := strconv.Atoi(c_str)

	return a_num * b_num * c_num
}

func main() {
	data := utils.FileParse("input.txt")
	// ans := partOne(data)
	ans := partTwo(data)
	fmt.Println(ans)
}
