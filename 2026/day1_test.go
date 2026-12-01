package aoc2026

import (
	"bufio"
	"strings"
	"testing"
)

var listSample string = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestGetThreeMostCommonValues(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader(listSample))

	got := GetMultiplicationOfThreeMostCommonValues(scanner)
	if got != 186276 {
		t.Errorf("GetMultiplicationOfThreeMostCommonValues = %d, expected 186276", got)
	}
}

func TestGetThreeLeastCommonValues(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader(listSample))

	got := GetMultiplicationOfThreeLeastCommonValues(scanner)
	if got != 193050 {
		t.Errorf("GetMultiplicationOfThreeLeastCommonValues = %d, expected 193050", got)
	}
}
