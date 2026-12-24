package audio

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// queryTimeout bounds one query. With the WaitDelay of the command, it keeps
// the whole call within the 5 seconds of RF-012.
const queryTimeout = 4 * time.Second

// endpoint is a device found by a backend, with the port currently in use when
// the backend reports one. An empty port means it is unknown.
type endpoint struct {
	device Device
	port   string
}

// nameKey groups devices that would show the same name to the user. Devices in
// different directions never share a group, so they keep their plain names.
type nameKey struct {
	direction Direction
	name      string
}

// ListDevices returns the input and output devices of the current audio session,
// outputs first, with names sorted by the rules of lang. The zero language.Tag
// means Brazilian Portuguese. It does not change the audio state.
func ListDevices(ctx context.Context, lang language.Tag) ([]Device, error) {
	return listDevices(ctx, lang, dumpPipeWire)
}

// listDevices runs query under the query timeout and turns its response into
// devices. A failure returns no devices, never a partial list.
func listDevices(ctx context.Context, lang language.Tag, query func(context.Context) ([]byte, error)) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	data, err := query(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("list devices: %w", ErrTimeout)
		}
		return nil, fmt.Errorf("list devices: %w", err)
	}
	objects, err := decodeBatch(data)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	endpoints, err := decodeObjects(objects)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	return finishDevices(endpoints, lang), nil
}

// finishDevices turns the endpoints of a backend into the final list: it adds
// the port to repeated names and sorts outputs before inputs, then by name in
// the collation of lang and by ID. It returns a non-nil slice even when there
// are no endpoints.
func finishDevices(endpoints []endpoint, lang language.Tag) []Device {
	counts := countNames(endpoints)
	devices := make([]Device, 0, len(endpoints))
	for _, e := range endpoints {
		device := e.device
		if counts[nameKey{device.Direction, device.Name}] > 1 && e.port != "" {
			device.Name += " · " + e.port
		}
		devices = append(devices, device)
	}

	collator := newCollator(lang)
	slices.SortFunc(devices, func(a, b Device) int {
		return compareDevices(collator, a, b)
	})
	return devices
}

// newCollator returns the collator of lang. IgnoreCase makes "Fone" and "fone"
// equal, so the ID breaks the tie. Accents stay significant, because a Swedish
// "Ö" sorts after "Z" and a Loose collator would hide that.
func newCollator(lang language.Tag) *collate.Collator {
	if lang == (language.Tag{}) {
		lang = language.BrazilianPortuguese
	}
	return collate.New(lang, collate.IgnoreCase)
}

func countNames(endpoints []endpoint) map[nameKey]int {
	counts := make(map[nameKey]int, len(endpoints))
	for _, e := range endpoints {
		counts[nameKey{e.device.Direction, e.device.Name}]++
	}
	return counts
}

func compareDevices(collator *collate.Collator, a, b Device) int {
	if a.Direction != b.Direction {
		if a.Direction == Output {
			return -1
		}
		return 1
	}
	if byName := collator.CompareString(a.Name, b.Name); byName != 0 {
		return byName
	}
	return cmp.Compare(a.ID, b.ID)
}
