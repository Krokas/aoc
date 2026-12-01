package aoc2024

import "aoc/utils"

func Puzzles() []utils.Puzzle {
	return []utils.Puzzle{
		utils.ScannerPuzzle("Day 1, part 1: Total distance", "TestGetDistanceSum", "./2024/input/day1part1.txt", GetDistanceSum),
		utils.ScannerPuzzle("Day 1, part 2: Similarity score", "TestGetSimilarityScore", "./2024/input/day1part2.txt", GetSimilarityScore),
		utils.ScannerPuzzle("Day 2, part 1: Safe report count", "TestGetSafeReportSum", "./2024/input/day2part1.txt", GetSafeReportSum),
		utils.ScannerPuzzle("Day 2, part 2: Safe reports with Problem Dampener", "TestGetSafeReportWithProblemDampener", "./2024/input/day2part2.txt", GetSafeReportWithProblemDampener),
		utils.ScannerPuzzle("Day 3, part 1: Corrupted memory sum", "TestGetSumOfMultipiedCorruptedMemory", "./2024/input/day3part1.txt", GetSumOfMultipiedCorruptedMemory),
		utils.ScannerPuzzle("Day 3, part 2: Disableable corrupted memory sum", "TestGetSumofDisableableMultipieldCorruptedMemory", "./2024/input/day3part2.txt", GetSumofDisableableMultipieldCorruptedMemory),
		utils.ScannerPuzzle("Day 4, part 1: Word search sum", "TestGetSumOfWordOccuranceInWordSearch", "./2024/input/day4part1.txt", GetSumOfWordOccuranceInWordSearch),
		utils.ScannerPuzzle("Day 4, part 2: X-MAS count", "TestGetSumOfXCrossedWords", "./2024/input/day4part2.txt", GetSumOfXCrossedWords),
		utils.ScannerPuzzle("Day 5, part 1: Sum of middle page numbers", "TestGetSumOfMiddlePageNumbers", "./2024/input/day5part1.txt", GetSumOfMiddlePageNumbers),
		utils.ScannerPuzzle("Day 5, part 2: Incorrectly ordered middle pages", "TestGetSumOfIncorrectlyOrderedUpdateMiddlePages", "./2024/input/day5part2.txt", GetSumOfIncorrectlyOrderedUpdateMiddlePages),
		utils.ScannerPuzzle("Day 6, part 1: Areas visited by guard", "TestGetGuardVisitedAreaCount", "./2024/input/day6part1.txt", GetGuardVisitedAreaCount),
		utils.ScannerPuzzle("Day 6, part 2: Number of guard loops", "TestGetPossibleGuardLoopCount", "./2024/input/day6part2.txt", GetPossibleGuardLoopCount),
	}
}
