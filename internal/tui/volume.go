package tui

// maxVolume is the highest volume the interface asks for. A volume above it,
// set by another program, can still be lowered.
const maxVolume = 150

// fitDelta returns the part of delta that keeps volume within 0 and maxVolume.
// A volume already above maxVolume can go down but not up.
func fitDelta(volume, delta int) int {
	if delta > 0 {
		ceiling := max(volume, maxVolume)
		return min(delta, ceiling-volume)
	}
	return max(delta, -volume)
}

// volumeChange is a volume change in progress. Its points are sent in batches,
// and pending holds the ones not sent yet.
type volumeChange struct {
	target  int // volume expected once every key press is applied
	pending int // points asked for but not sent yet
}

// pressed applies one key press of step points. The limits are checked
// against target, so the order of the presses counts: at the ceiling, l adds
// nothing, and an h right after lowers the volume at once.
func (c volumeChange) pressed(step int) volumeChange {
	delta := fitDelta(c.target, step)
	c.target += delta
	c.pending += delta
	return c
}
