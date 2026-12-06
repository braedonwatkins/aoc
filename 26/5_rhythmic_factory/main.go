package main

import (
	"aoc/utils"
	"fmt"
	"strconv"
	"strings"
)

// input (a str, num str): a number to append
// output (r str): the appended number... whodathunk
func append(num string, a string) string {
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
func replaceAll(num string, conv string) string {
	// TODO: I feel like there's gotta be something more elegant
	split := strings.Split(conv, "->")
	before := split[0]
	after := split[1]

	return strings.ReplaceAll(num, before, after)
}

// input: (str) of some int
// output: (str) same int with rightmost digit truncated
func bksp(num string, _ string) string {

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
func oct(num string, _ string) string {
	FROM_BASE := 10
	TO_BASE := 8
	decimalVal, _ := strconv.ParseInt(num, FROM_BASE, 64)

	return strconv.FormatInt(decimalVal, TO_BASE)
}

type Button struct {
	operation func(string, string) string
	argument  string
}

func partOne(data string) int {
	// words := utils.WordParse(data)

	//[9] [*9] [/2] [1->9] [oct] [bksp]
	// TODO: maybe make a real parsing system but to save on time, and since input is small, I'm hardcoding this
	// TEST
	// buttons := []Button{
	// 	{append, "9"},
	// 	{mult, "9"},
	// 	{div, "2"},
	// 	{replaceAll, "1->9"},
	// 	{oct, ""},
	// 	{bksp, ""},
	// }
	// REAL INPUT DONT  COMMIT
	//  [*7] [*8] [bksp] [0->1] [1->9] [oct] [8] [/2] [9]
	buttons := []Button{
		{mult, "7"},
		{mult, "8"},
		{bksp, ""},
		{replaceAll, "1->9"},
		{replaceAll, "0->1"},
		{oct, ""},
		{append, "8"},
		{div, "2"},
		{append, "9"},
	}

	// TIL: forgot that sets arent really a thing
	results := map[string]struct{}{"0": {}}
	current := map[string]struct{}{"0": {}}

	for i := 0; i < 3; i++ {
		next := make(map[string]struct{})

		for value := range current {
			for _, button := range buttons {
				res := button.operation(value, button.argument)
				next[res] = struct{}{}
				results[res] = struct{}{}
			}
		}

		current = next
	}

	total := 0
	for key, _ := range results {
		key_num, _ := strconv.Atoi(key)
		total += key_num
	}

	return total
}

func partTwo(data string) int {
	// oh my god p2 is literally unlimited input... skipping for now...
	return -1
}

func main() {
	data := utils.FileParse("input.txt")
	ans := partOne(data)
	// ans := partTwo(data)
	fmt.Println(ans)
}
