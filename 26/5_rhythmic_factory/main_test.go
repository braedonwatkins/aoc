package main

import (
	"aoc/utils"
	"slices"
	"testing"
)

func TestAppend(t *testing.T) {
	result := []string{append("3", "0"), append("3", append("3", "0"))}
	expected := []string{"3", "33"}

	if !slices.Equal(result, expected) {
		t.Errorf("expected result was %q, but got %q instead",
			expected,
			result)
	}
}

func TestReplaceAll(t *testing.T) {
	//TODO: There's gotta be better tests
	result := []string{replaceAll("10101", "1->0"), replaceAll("1", "1->0")}
	expected := []string{"00000", "0"}

	if !slices.Equal(result, expected) {
		t.Errorf("expected result was %q, but got %q instead",
			expected,
			result)
	}
}

func TestBksp(t *testing.T) {
	result := []string{bksp("0", ""), bksp("7", ""), bksp("10", ""), bksp(bksp("10", ""), ""), bksp(bksp("0", ""), ""), bksp("1999", "")}
	expected := []string{"0", "0", "1", "0", "0", "199"}

	if !slices.Equal(result, expected) {
		t.Errorf("expected result was %q, but got %q instead",
			expected,
			result)
	}
}

func TestOct(t *testing.T) {
	result := []string{oct("0", ""), oct("7", ""), oct("8", ""), oct(oct("8", ""), ""), oct(oct("7", ""), ""), oct("12", "")}
	expected := []string{"0", "7", "10", "12", "7", "14"}

	if !slices.Equal(result, expected) {
		t.Errorf("expected result was %q, but got %q instead",
			expected,
			result)
	}
}

func TestOne(t *testing.T) {
	input := utils.FileParse("test.txt")
	// expected := 4268
	expected := -1
	result := partOne(input)

	if result != expected {
		t.Errorf(
			"expected result was %d, but got %d instead",
			expected,
			result,
		)
	}
}

func TestTwo(t *testing.T) {
	input := utils.FileParse("test.txt")
	expected := -1
	result := partTwo(input)

	if result != expected {
		t.Errorf(
			"expected result was %d, but got %d instead",
			expected,
			result,
		)
	}
}
