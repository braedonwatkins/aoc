package main

import (
	"aoc/utils"
	"fmt"
	"strings"
)

func isValid(line string, sequenceLength int) bool {
	slots := make([]byte, sequenceLength)

	for i := 0; i < len(line); i++ {
		c := line[i]

		if c == '?' {
			continue
		}

		slot := i % sequenceLength

		if slots[slot] == 0 {
			slots[slot] = c
		} else if slots[slot] != c {
			return false
		}
	}

	return true
}

func minInstructions(line string) int {
	for k := 1; k <= len(line); k++ {
		if isValid(line, k) {
			return k
		}
	}
	return len(line)
}

func partOne(data string) int {
	lines := utils.LineParse(data)
	total := 0

	for _, line := range lines {
		total += minInstructions(line)
	}

	return total
}

func partTwo(data string) int {
	lines := utils.LineParse(data)
	line := strings.Join(lines, "")

	return partOne(line)
}

func main() {
	data := utils.FileParse("input.txt")
	// ans := partOne(data)
	ans := partTwo(data)
	fmt.Println(ans)
}
