package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "run" {
		exitOnError(runPuzzle(os.Args[2:]))
		return
	}

	years, err := loadYears()
	exitOnError(err)

	final, err := tea.NewProgram(initialModel(years), tea.WithAltScreen()).Run()

	// Do not leave a solution running in the background after quitting.
	if m, ok := final.(Model); ok && m.job != nil {
		m.job.cancel()
		<-m.job.done
	}
	exitOnError(err)
}

func exitOnError(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
