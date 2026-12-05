package main

import (
	"bytes"
	"context"
	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
	"time"
)

func TestRunQuitsOnQ(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var stderr, output bytes.Buffer
	status := run(&stderr, func(context.Context) (audio.Snapshot, error) { return audio.Snapshot{}, nil }, tea.WithContext(ctx), tea.WithInput(strings.NewReader("q")), tea.WithOutput(&output), tea.WithoutSignalHandler())
	if status != 0 || stderr.Len() != 0 || !strings.Contains(output.String(), "knob") {
		t.Fatalf("status=%d stderr=%q output=%q", status, stderr.String(), output.String())
	}
}

var _ tui.DiscoverFunc
