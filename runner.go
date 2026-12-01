package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const testTimeout = time.Minute

// job is a solution or a test run in a child process. A child keeps whatever
// the solutions print off the TUI's screen, survives their log.Fatal calls and
// can be killed when a solution never finishes.
type job struct {
	title  string
	cancel context.CancelFunc
	done   chan struct{}
}

type jobDoneMsg struct {
	job     *job
	output  string
	err     error
	elapsed time.Duration
}

func startJob(title string, name string, args ...string) (*job, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{title: title, cancel: cancel, done: make(chan struct{})}

	return j, func() tea.Msg {
		defer close(j.done)
		defer cancel()

		cmd := exec.CommandContext(ctx, name, args...)
		// `go test` starts a process of its own which may hold the output open after a kill.
		cmd.WaitDelay = time.Second

		start := time.Now()
		output, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			err = errors.New("cancelled")
		}

		return jobDoneMsg{job: j, output: string(output), err: err, elapsed: time.Since(start)}
	}
}

func startTests(title string, pkg string, test string) (*job, tea.Cmd) {
	// -count=1 bypasses the test cache, so tests really are run.
	args := []string{"test", "-v", "-count=1", "-timeout", testTimeout.String()}
	if test != "" {
		args = append(args, "-run", "^"+test+"$")
	}

	return startJob(title, "go", append(args, pkg)...)
}

func startAnswer(title string, yearName string, puzzle int) (*job, tea.Cmd) {
	executable, err := os.Executable()
	if err != nil {
		executable = os.Args[0]
	}

	return startJob(title, executable, "run", yearName, strconv.Itoa(puzzle))
}

// runPuzzle is the child process side of startAnswer.
func runPuzzle(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: run <year> <puzzle index>")
	}

	puzzles := puzzlesByYear[args[0]].puzzles
	index, err := strconv.Atoi(args[1])
	if err != nil || index < 0 || index >= len(puzzles) {
		return fmt.Errorf("no puzzle %q in year %q", args[1], args[0])
	}
	if puzzles[index].Run == nil {
		return errors.New("not solved yet")
	}

	puzzles[index].Run()

	return nil
}

func (msg jobDoneMsg) String() string {
	status := okStyle.Render("Done")
	if msg.err != nil {
		status = errorStyle.Render("Failed: " + msg.err.Error())
	}

	return strings.TrimSpace(msg.output) + "\n\n" +
		fmt.Sprintf("%s (%s)", status, msg.elapsed.Round(time.Millisecond))
}
