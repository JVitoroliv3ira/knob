package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRunQuitsOnQ(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	var stderr, output bytes.Buffer
	status := run(&stderr,
		tea.WithContext(ctx),
		tea.WithInput(strings.NewReader("q")),
		tea.WithOutput(&output),
		tea.WithoutSignalHandler(),
	)

	if status != 0 {
		t.Fatalf("run() status = %d, want 0; stderr: %q", status, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("run() wrote to stderr: %q", stderr.String())
	}
	if !strings.Contains(output.String(), "Knob") {
		t.Fatalf("output %q does not contain application name", output.String())
	}
}

func TestRunReportsProgramError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stderr bytes.Buffer
	status := run(&stderr,
		tea.WithContext(ctx),
		tea.WithInput(nil),
		tea.WithOutput(io.Discard),
		tea.WithoutSignalHandler(),
	)

	if status != 1 {
		t.Fatalf("run() status = %d, want 1", status)
	}
	if !strings.Contains(stderr.String(), "knob:") {
		t.Fatalf("stderr %q does not contain a CLI diagnostic", stderr.String())
	}
	if stderr.Len() <= len("knob:") {
		t.Fatalf("stderr %q does not include the program error", stderr.String())
	}
}
