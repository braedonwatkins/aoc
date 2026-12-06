package main

import (
	"aoc/utils"
	"fmt"
)

func partOne(data string) int {
	lines := utils.LineParse(data)
	target := lines[2]
	fmt.Println(target)

	cur := []rune{rune(target[0])} // this feels a bit awkward, no?
	wildcard := '?'

	// determine where mod string matches
	for i, t := range target {
		cur_len := len(cur)
		if cur[i%cur_len] == t || wildcard == t {
		} else {
			// append wildcards until: character match, wildcard replacement, or len max
			for cur_len < i+1 {
				cur = append(cur, wildcard)
				cur_len = len(cur)

				if cur[i%cur_len] == t {
					break
				}

				if cur[i%cur_len] == wildcard {
					cur[i%cur_len] = t
					break
				}

				if cur_len == len(target) {
					cur[cur_len-1] = t
					return len(cur)
				}
			}
		}
	}

	// if we had to fill the wildcards this is where I would do it
	return len(cur)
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
