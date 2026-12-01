package utils

import "bufio"

// Puzzle is one runnable entry of a year.
type Puzzle struct {
	Name string
	Test string // name of the Go test covering it, empty if there is none
	Run  func() // prints the answer, nil if it is not solved yet
}

// ScannerPuzzle builds a Puzzle out of a solution that reads its input from a scanner.
func ScannerPuzzle(name string, test string, input string, solve func(*bufio.Scanner) int) Puzzle {
	return Puzzle{
		Name: name,
		Test: test,
		Run: func() {
			file := OpenFile(input)
			defer file.Close()

			WarnWithIntValue(name, solve(bufio.NewScanner(file)))
		},
	}
}
