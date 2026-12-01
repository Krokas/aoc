package main

import (
	aoc2021 "aoc/2021"
	aoc2022 "aoc/start/2022"
	aoc2023 "aoc/start/2023"
	aoc2024 "aoc/start/2024"
	aoc2025 "aoc/start/2025"
	aoc2026 "aoc/start/2026"
	"aoc/utils"
	"os"
	"strconv"
)

type year struct {
	name    string
	pkg     string // what to hand to `go test`
	puzzles []utils.Puzzle
}

// Add a line here when starting a new year.
var puzzlesByYear = map[string]year{
	// 2021 and 2022 are separate modules, so `go test ./<year>` does not reach them.
	"2021": {pkg: "aoc/2021", puzzles: aoc2021.Puzzles()},
	"2022": {pkg: "aoc/start/2022", puzzles: aoc2022.Puzzles()},
	"2023": {puzzles: aoc2023.Puzzles()},
	"2024": {puzzles: aoc2024.Puzzles()},
	"2025": {puzzles: aoc2025.Puzzles()},
	"2026": {puzzles: aoc2026.Puzzles()},
}

// loadYears lists every numeric folder, including years without puzzles yet.
func loadYears() ([]year, error) {
	entries, err := os.ReadDir("./")
	if err != nil {
		return nil, err
	}

	var years []year
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil || !e.IsDir() {
			continue
		}

		y := puzzlesByYear[e.Name()]
		y.name = e.Name()
		if y.pkg == "" {
			y.pkg = "./" + e.Name()
		}
		years = append(years, y)
	}

	return years, nil
}
