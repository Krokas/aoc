package aoc2021

import "aoc/utils"

func Puzzles() []utils.Puzzle {
	sonar := SonarSweep{Input: "./2021/input/day1.txt"}
	submarine := Submarine{Input: "./2021/input/day2.txt"}
	diagnostics := Diagnostics{Input: "./2021/input/day3.txt"}

	return []utils.Puzzle{
		{Name: "Day 1, part 1: Depth measurement increase", Run: func() {
			utils.WarnWithIntValue("Depth measurement increase", sonar.CountDepthMesurementIncrease())
		}},
		{Name: "Day 1, part 2: Three sonar measurements window", Run: sonar.ThreeMeasurementsWindow},
		{Name: "Day 2, part 1: Navigate", Run: submarine.Navigate},
		{Name: "Day 2, part 2: Steer", Run: submarine.Steer},
		{Name: "Day 3, part 1: Power consumption", Run: diagnostics.GetPowerConsumption},
		{Name: "Day 3, part 2: Life support rating", Run: diagnostics.GetLifeSupportRating},
	}
}
