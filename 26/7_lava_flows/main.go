package main

import (
	"aoc/utils"
	"fmt"
	"strconv"
	"strings"
)

type InstructionType int

const (
	At InstructionType = iota
	From
	Between
)

type Coordinate struct {
	X, Y int
}

type Instruction struct {
	Type InstructionType

	// At
	coordinate Coordinate

	// From
	Source string
	Offset Coordinate

	// Between
	SourceA string
	SourceB string
}

func ParseInstruction(line string) (string, Instruction) {
	var inst Instruction
	var destination, remainder string

	switch {
	case strings.Contains(line, "between"):
		destination, remainder, _ = strings.Cut(line, " is between ")

		sources := strings.Split(remainder, " and ")

		inst = Instruction{
			Type:    Between,
			SourceA: sources[0],
			SourceB: sources[1],
		}

	case strings.Contains(line, " at "):
		destination, remainder, _ = strings.Cut(line, " is at ")

		coords := strings.Split(remainder, ",")

		x, _ := strconv.Atoi(coords[0])

		y, _ := strconv.Atoi(coords[1])

		inst = Instruction{
			Type:       At,
			coordinate: Coordinate{X: x, Y: y},
		}

	case strings.Contains(line, " from "):
		destination, remainder, _ = strings.Cut(line, " is ")

		offsetStr, source, _ := strings.Cut(remainder, " from ")

		coords := strings.Split(offsetStr, ",")

		x, _ := strconv.Atoi(coords[0])

		y, _ := strconv.Atoi(coords[1])

		inst = Instruction{
			Type:   From,
			Source: source,
			Offset: Coordinate{X: x, Y: y},
		}

	default:
		return "", inst
	}

	return destination, inst
}

func partOne(data string) int {
	lines := utils.LineParse(data)
	instructions := map[string]Instruction{}

	for _, line := range lines {
		dest, inst := ParseInstruction(line)
		instructions[dest] = inst
	}
	fmt.Println(instructions)

	return -1
}

func partTwo(data string) int {
	return -1
}

func main() {
	data := utils.FileParse("test.txt")
	ans := partOne(data)
	// ans := partTwo(data)
	fmt.Println(ans)
}
