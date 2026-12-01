package aoc2022

import "aoc/utils"

func Puzzles() []utils.Puzzle {
	return []utils.Puzzle{
		utils.ScannerPuzzle("Day 1, part 1: Top total calories by elf", "TestTotalMostCalories", "./2022/input/day1.txt", TotalMostCalories),
		utils.ScannerPuzzle("Day 1, part 2: Top three total calories", "TestTopThreeTotalMostCalories", "./2022/input/day1.txt", TopThreeTotalMostCalories),
		utils.ScannerPuzzle("Day 2, part 1: Rock Paper Scissors score", "TestCheatingTotalScore", "./2022/input/day2.txt", CheatingTotalScore),
		utils.ScannerPuzzle("Day 2, part 2: Rock Paper Scissors full strategy", "TestUltraTopSecretGuideForCheating", "./2022/input/day2.txt", UltraTopSecretGuideForCheating),
		utils.ScannerPuzzle("Day 3, part 1: Total priority of items", "TestTotalPrioritizedItemsInRucksacks", "./2022/input/day3.txt", TotalPrioritizedItemsInRucksacks),
		utils.ScannerPuzzle("Day 3, part 2: Total priority of badges", "TestTotalBadgePriorities", "./2022/input/day3.txt", TotalBadgePriorities),
		utils.ScannerPuzzle("Day 4, part 1: Fully contained pairs", "TestTotalFullyContainedPairs", "./2022/input/day4.txt", TotalFullyContainedPairs),
		utils.ScannerPuzzle("Day 4, part 2: Overlapping pairs", "TestTotalOverlapingPairs", "./2022/input/day4.txt", TotalOverlapingPairs),
	}
}
