package main

import (
	"aoc/utils"
	"fmt"
)

func lookDown() {}

func partOne(data string) int {
	grid := utils.GridParse(data)
	sqrCount := 0

	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] == '#' {
				// look forward
				k := j + 1
				for k < len(grid[i]) {
					// fmt.Printf("%q", grid[i][k])
					if grid[i][k] == '#' {
						// look down
						dist := k - j
						// fmt.Println(dist, i, j, k)
						if i+dist < len(grid) && grid[i+dist][j] == '#' && grid[i+dist][k] == '#' {
							sqrCount++
						}
					}
					k++
				}

				// fmt.Printf("%d, %d, %q\n", i, j, grid[i][j])
			}
		}
	}
	return sqrCount
}

func partTwo(data string) int {
	// just copying part one, too lazy to split into fns
	grid := utils.GridParse(data)
	sqrCount := 0

	// normal square look
	// TODO: would be cool to optimize this. saw some talk about trees and vectors idk
	for i := range grid {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] == '#' {
				// look forward
				k := j + 1
				for k < len(grid[i]) {
					if grid[i][k] == '#' {
						// look down
						dist := k - j
						if i+dist < len(grid) && grid[i+dist][j] == '#' && grid[i+dist][k] == '#' {
							sqrCount++
						}
					}
					k++
				}

				// rot square look
				tmp_i := i
				tmp_j := j
				for a := 1; a < len(grid); a++ {
					for b := 1; b < len(grid[i]); b++ {
						if i+b < len(grid) && j-a > -1 && grid[i+b][j-a] == '#' {
							i += b
							j -= a

							if i+a < len(grid) && j+b < len(grid[i+a]) && grid[i+a][j+b] == '#' {
								i += a
								j += b

								if i-b > -1 && j+a < len(grid[i-b]) && grid[i-b][j+a] == '#' {
									sqrCount++
								}
							}
						}

						i = tmp_i
						j = tmp_j
					}
				}

			}
		}
	}

	return sqrCount
}

func main() {
	data := utils.FileParse("input.txt")
	// ans := partOne(data)
	ans := partTwo(data)
	fmt.Println(ans)
}
