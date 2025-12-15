package main

import (
	"flag"
	"os"
	"testing"
	"time"
)

func TestParseFlagsDefaultValue(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up args with no flags (should use default)
	os.Args = []string{"sift"}

	opts := parseFlags()
	expected := 3 * time.Second

	if opts.refreshInterval != expected {
		t.Errorf("Expected default interval %v, got %v", expected, opts.refreshInterval)
	}
	if opts.top {
		t.Error("Expected --top to default to false")
	}
}

func TestParseFlagsCustomValue(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up args with custom refresh interval
	os.Args = []string{"sift", "--refresh-interval", "10"}

	opts := parseFlags()
	expected := 10 * time.Second

	if opts.refreshInterval != expected {
		t.Errorf("Expected custom interval %v, got %v", expected, opts.refreshInterval)
	}
}

func TestParseFlagsShortForm(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up args with short form flag
	os.Args = []string{"sift", "--refresh-interval=5"}

	opts := parseFlags()
	expected := 5 * time.Second

	if opts.refreshInterval != expected {
		t.Errorf("Expected interval %v, got %v", expected, opts.refreshInterval)
	}
}

func TestParseFlagsZeroValue(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up args with zero refresh interval
	os.Args = []string{"sift", "--refresh-interval", "0"}

	opts := parseFlags()
	expected := 0 * time.Second

	if opts.refreshInterval != expected {
		t.Errorf("Expected zero interval %v, got %v", expected, opts.refreshInterval)
	}
}

func TestParseFlagsLargeValue(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up args with large refresh interval
	os.Args = []string{"sift", "--refresh-interval", "3600"}

	opts := parseFlags()
	expected := 3600 * time.Second

	if opts.refreshInterval != expected {
		t.Errorf("Expected large interval %v, got %v", expected, opts.refreshInterval)
	}
}

func TestParseFlagsTopMode(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	os.Args = []string{"sift", "--top"}

	opts := parseFlags()
	if !opts.top {
		t.Error("Expected --top to be true")
	}
	if opts.refreshInterval != 3*time.Second {
		t.Errorf("Expected default interval %v, got %v", 3*time.Second, opts.refreshInterval)
	}
}

func TestParseFlagsTopModeWithRefreshInterval(t *testing.T) {
	// Reset flag.CommandLine to avoid conflicts with other tests
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	os.Args = []string{"sift", "--top", "--refresh-interval", "12"}

	opts := parseFlags()
	if !opts.top {
		t.Error("Expected --top to be true")
	}
	if opts.refreshInterval != 12*time.Second {
		t.Errorf("Expected interval %v, got %v", 12*time.Second, opts.refreshInterval)
	}
}
