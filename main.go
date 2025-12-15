// A CLI tool for prioritizing tasks in Things 3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

var refreshInterval time.Duration

type options struct {
	refreshInterval time.Duration
	top             bool
}

func parseFlags() options {
	refreshIntervalSeconds := flag.Int("refresh-interval", 3, "Refresh interval in seconds")
	top := flag.Bool("top", false, "Print the top fully prioritized item and exit")
	flag.Parse()
	return options{
		refreshInterval: time.Duration(*refreshIntervalSeconds) * time.Second,
		top:             *top,
	}
}

func runTopMode(stdout io.Writer) error {
	msg := getTasksFromThings()
	var tasks []task
	switch msg := msg.(type) {
	case tasksMsg:
		tasks = msg.Tasks
	case errorMsg:
		return msg.err
	default:
		return errors.New("unexpected message while fetching tasks")
	}

	loadMsg := loadRelationships(tasks)()
	switch loadMsg := loadMsg.(type) {
	case initialTasksMsg:
		tasks = loadMsg.Tasks
	case errorMsg:
		return loadMsg.err
	default:
		return errors.New("unexpected message while loading relationships")
	}

	top := getTopPrioritizedTask(tasks)
	if top != nil {
		_, err := fmt.Fprintln(stdout, top.Name)
		return err
	}
	return nil
}

func main() {
	opts := parseFlags()
	refreshInterval = opts.refreshInterval

	if opts.top {
		if err := runTopMode(os.Stdout); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	Logger.Info("Starting sift-terminal")
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		Logger.Fatal(err)
	}
}
