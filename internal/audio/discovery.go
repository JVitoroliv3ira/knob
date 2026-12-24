package audio

import (
	"cmp"
	"slices"
)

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

// finishDevices turns the endpoints of a backend into the final list: it adds
// the port to repeated names and sorts outputs before inputs, then by name and
// ID. It returns a non-nil slice even when there are no endpoints.
func finishDevices(endpoints []endpoint) []Device {
	counts := countNames(endpoints)
	devices := make([]Device, 0, len(endpoints))
	for _, e := range endpoints {
		device := e.device
		if counts[nameKey{device.Direction, device.Name}] > 1 && e.port != "" {
			device.Name += " · " + e.port
		}
		devices = append(devices, device)
	}
	slices.SortFunc(devices, compareDevices)
	return devices
}

func countNames(endpoints []endpoint) map[nameKey]int {
	counts := make(map[nameKey]int, len(endpoints))
	for _, e := range endpoints {
		counts[nameKey{e.device.Direction, e.device.Name}]++
	}
	return counts
}

func compareDevices(a, b Device) int {
	if a.Direction != b.Direction {
		if a.Direction == Output {
			return -1
		}
		return 1
	}
	if byName := cmp.Compare(a.Name, b.Name); byName != 0 {
		return byName
	}
	return cmp.Compare(a.ID, b.ID)
}
