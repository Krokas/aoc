package aoc2023

import "aoc/utils"

func Puzzles() []utils.Puzzle {
	return []utils.Puzzle{
		utils.ScannerPuzzle("Day 1, part 1: Calibration value", "TestGetCalibrationValuesSum", "./2023/input/day1part1.txt", GetCalibrationValuesSum),
		utils.ScannerPuzzle("Day 1, part 2: Spelled calibration value", "TestGetSpelledCalibrationValuesSum", "./2023/input/day1part2.txt", GetSpelledCalibrationValuesSum),
		utils.ScannerPuzzle("Day 2, part 1: Valid game count", "TestGetSumOfGameIds", "./2023/input/day2part1.txt", GetSumOfGameIds),
		utils.ScannerPuzzle("Day 2, part 2: Sum of power of games", "TestGetPowerOfGamesSum", "./2023/input/day2part2.txt", GetPowerOfGamesSum),
	}
}
