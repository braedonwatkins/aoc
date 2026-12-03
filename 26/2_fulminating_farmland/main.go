package main

import (
	"aoc/utils"
	"cmp"
	"fmt"
	"slices"
)

func partOne(data string) int {
	directions := utils.LineParse(data)[0]

	// 1. enum chars to movement amount
	color_points := map[rune]int{}
	color_points['r'] = 1
	color_points['o'] = 2
	color_points['y'] = 3
	color_points['g'] = 4
	color_points['b'] = 5
	color_points['v'] = 6

	// 2. given current position, determine movement to next position
	cur_pos := 1
	for _, dir := range directions {
		// distance = (cur_pos % 7) + color_points[dir]
		fmt.Printf("%q", dir)
		distance := 0
		rel_pos := cur_pos % 6
		// if we haven't passed it simply move up
		if rel_pos < color_points[dir] {
			distance = color_points[dir] - rel_pos
		} else if rel_pos == color_points[dir] {
			distance = 6
		} else {
			distance = (6 - rel_pos) + color_points[dir]
		}
		// if we've already passed it we need to go to the next matching char

		cur_pos += distance
		fmt.Println(cur_pos, distance)
	}

	// 3. track movement throughout and return
	return cur_pos - 1
}

func partTwo(data string) int {
	directions := []rune(utils.LineParse(data)[0])

	// given the directions, sort s.t. r's first, then reverse mapping (v's, b's, g's, y's, finally o's)
	color_points := map[rune]int{}
	// TODO: THIS IS GROSS ... wish there was a more elegant way to encode that r is longer distance in this case
	color_points['r'] = 6
	color_points['o'] = 1
	color_points['y'] = 2
	color_points['g'] = 3
	color_points['b'] = 4
	color_points['v'] = 5

	slices.SortFunc(directions, func(a, b rune) int {
		return cmp.Compare(color_points[b], color_points[a])
	})

	fmt.Printf("%q", directions)

	// then calc distance on that string ( feed as an arg to partOne )
	distance := partOne(string(directions))
	return distance
}

func main() {
	data := utils.FileParse("input.txt")
	// ans := partOne(data)
	ans := partTwo(data)
	fmt.Println(ans)
}
