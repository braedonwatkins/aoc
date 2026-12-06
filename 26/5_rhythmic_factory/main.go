package main

import (
	"aoc/utils"
	"fmt"
	"strconv"
	"strings"
)

// input (a str, num str): a number to append
// output (r str): the appended number... whodathunk
func append(a string, num string) string {
	if num == "0" {
		return a
	}

	return num + a
}

// input (a str, b str)
// output (r str): standard mult
func mult(a string, b string) string {
	num_a, _ := strconv.Atoi(a)
	num_b, _ := strconv.Atoi(b)
	return strconv.Itoa(num_a * num_b)
}

// input (n str, d str)
// output (q str): floor division
func div(n string, d string) string {
	num_n, _ := strconv.Atoi(n)
	num_d, _ := strconv.Atoi(d)

	q := num_n / num_d // TIL: golang int division auto-floors. Nice!
	return strconv.Itoa(q)
}

// input: (conv str, num str) conv is string of format A->B, num is str of int
// output: (str) the num int where all instances of A are converted into B
func replaceAll(conv string, num string) string {
	// TODO: I feel like there's gotta be something more elegant
	split := strings.Split(conv, "->")
	before := split[0]
	after := split[1]

	return strings.ReplaceAll(num, before, after)
}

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
	words := utils.WordParse(data)

	fmt.Println(words)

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
