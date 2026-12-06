package main

import (
	"aoc/utils"
	"fmt"
	"strconv"
)

// input: (str) of some int
// output: (str) same int with rightmost digit truncated
func bksp(num string) string {

	// if 0 dont do anything
	if num == "0" {
		return num
	}

	num_arr := []rune(num)
	num_len := len(num_arr)

	// if one digit just turn into 0
	if num_len == 1 {
		return "0"
	}

	return string(num_arr[:num_len-1])

}

// input: (str) of some int in base 10
// output: (str) of that int in octal
func oct(num string) string {
	FROM_BASE := 10
	TO_BASE := 8
	decimalVal, _ := strconv.ParseInt(num, FROM_BASE, 64)

	return strconv.FormatInt(decimalVal, TO_BASE)
}

func partOne(data string) int {
	_ = utils.LineParse(data)[0]
	return -1
}

func partTwo(data string) int {
	return -1
}

func main() {
	data := utils.FileParse("input.txt")
	ans := partOne(data)
	// ans := partTwo(data)
	fmt.Println(ans)
}
