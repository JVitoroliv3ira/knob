package audio

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestDecodePactlListDevices(t *testing.T) {
	sinkData := []byte(`[
		{"name":"shared","description":"Studio"},
		{"name":"headphones","description":"Studio"}
	]`)
	sourceData := []byte(`[
		{"name":"shared","description":"Studio","monitor_source":""},
		{"name":"microphone","description":"Studio","monitor_source":""}
	]`)

	sinks, err := decodePactlList(context.Background(), sinkData, Output)
	if err != nil {
		t.Fatalf("decode sinks: %v", err)
	}
	sources, err := decodePactlList(context.Background(), sourceData, Input)
	if err != nil {
		t.Fatalf("decode sources: %v", err)
	}

	if got, want := sinks, []Device{
		{ID: "pactl:output:shared", Name: "Studio", Direction: Output},
		{ID: "pactl:output:headphones", Name: "Studio", Direction: Output},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("sinks = %#v, want %#v", got, want)
	}
	if got, want := sources, []Device{
		{ID: "pactl:input:shared", Name: "Studio", Direction: Input},
		{ID: "pactl:input:microphone", Name: "Studio", Direction: Input},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("sources = %#v, want %#v", got, want)
	}
	if sinks[0].ID == sources[0].ID {
		t.Errorf("same backend name in different directions produced duplicate ID %q", sinks[0].ID)
	}

	reordered, err := decodePactlList(context.Background(), []byte(`[
		{"name":"microphone","description":"Studio","monitor_source":""},
		{"name":"shared","description":"Studio","monitor_source":""}
	]`), Input)
	if err != nil {
		t.Fatalf("decode reordered sources: %v", err)
	}
	if sources[0].ID != reordered[1].ID || sources[1].ID != reordered[0].ID {
		t.Errorf("IDs changed after reordering: %v vs %v", sources, reordered)
	}
}

func TestDecodePactlListMonitors(t *testing.T) {
	data := []byte(`[
		{"name":"ordinary.endpoint","description":"Studio","monitor_source":"sink.backend"},
		{"name":"virtual.monitor","description":"Virtual monitor","monitor_source":""},
		{"name":"virtual.input","description":"Virtual input","monitor_source":""}
	]`)

	devices, err := decodePactlList(context.Background(), data, Input)
	if err != nil {
		t.Fatalf("decode sources: %v", err)
	}
	if got, want := devices, []Device{
		{ID: "pactl:input:virtual.monitor", Name: "Virtual monitor", Direction: Input},
		{ID: "pactl:input:virtual.input", Name: "Virtual input", Direction: Input},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("devices = %#v, want %#v", got, want)
	}
}

func TestDecodePactlListEmpty(t *testing.T) {
	devices, err := decodePactlList(context.Background(), []byte(`[]`), Output)
	if err != nil {
		t.Fatalf("decode empty list: %v", err)
	}
	if devices == nil || len(devices) != 0 {
		t.Errorf("devices = %#v, want non-nil empty slice", devices)
	}
}

func TestDecodePactlListDisplayName(t *testing.T) {
	tests := []struct {
		name        string
		description string
	}{
		{name: "absent", description: `{"name":"device"}`},
		{name: "null", description: `{"name":"device","description":null}`},
		{name: "blank", description: `{"name":"device","description":"  "}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			devices, err := decodePactlList(context.Background(), []byte("["+tt.description+"]"), Output)
			if err != nil {
				t.Fatalf("decode device: %v", err)
			}
			if len(devices) != 1 || devices[0].Name != "device" {
				t.Errorf("devices = %#v, want display name fallback to backend name", devices)
			}
		})
	}
}

func TestDecodePactlListInvalid(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "malformed JSON", data: `[`},
		{name: "null", data: `null`},
		{name: "top-level object", data: `{}`},
		{name: "non-object entry", data: `[1]`},
		{name: "missing name", data: `[{"description":"Studio"}]`},
		{name: "blank name", data: `[{"name":"  "}]`},
		{name: "wrong name type", data: `[{"name":1}]`},
		{name: "wrong description type", data: `[{"name":"device","description":1}]`},
		{name: "wrong monitor type", data: `[{"name":"device","monitor_source":1}]`},
		{name: "duplicate retained names", data: `[{"name":"device"},{"name":"device"}]`},
		{name: "malformed after valid", data: `[{"name":"device"},1]`},
		{name: "trailing JSON", data: `[{"name":"device"}] {}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			devices, err := decodePactlList(context.Background(), []byte(tt.data), Input)
			if !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("error = %v, want ErrInvalidResponse", err)
			}
			if devices != nil {
				t.Errorf("devices = %#v, want nil on invalid response", devices)
			}
		})
	}
}

func TestDecodePactlListCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	devices, err := decodePactlList(ctx, []byte(`[{"name":"device"}]`), Input)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if devices != nil {
		t.Errorf("devices = %#v, want nil on cancellation", devices)
	}
}
