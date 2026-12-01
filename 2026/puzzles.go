package aoc2026

import "aoc/utils"

func Puzzles() []utils.Puzzle {
	return []utils.Puzzle{
		utils.ScannerPuzzle(
			"Day 1, part 1: Multiplication of three most common values",
			"TestGetMultiplicationOfThreeMostCommonValues",
			"./2026/input/day1part1.txt",
			GetMultiplicationOfThreeMostCommonValues,
		),

		utils.ScannerPuzzle(
			"Day 1, part 2: Multiplication of three least common values",
			"TestGetMultiplicationOfThreeLeastCommonValues",
			"./2026/input/day1part1.txt",
			GetMultiplicationOfThreeLeastCommonValues,
		),
	}
}
