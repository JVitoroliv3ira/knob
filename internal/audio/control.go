package audio

import (
	"context"
	"time"
)

// controlTimeout bounds one change. The system answers at once, so a longer
// wait means the change is stuck, and the interface can move on.
const controlTimeout = 2 * time.Second

// ChangeVolume adds delta percentage points to the volume of a device. It
// keeps the balance between channels and does not limit the result.
func ChangeVolume(ctx context.Context, id string, delta int) error {
	direction, name, err := parseDeviceID(id)
	if err != nil {
		return err
	}
	return runControl(ctx, controlTimeout, pactl, volumeArgs(direction, name, delta)...)
}

// SetMuted mutes or unmutes a device. It leaves the volume as it is.
func SetMuted(ctx context.Context, id string, muted bool) error {
	direction, name, err := parseDeviceID(id)
	if err != nil {
		return err
	}
	return runControl(ctx, controlTimeout, pactl, muteArgs(direction, name, muted)...)
}

// SetDefault makes a device the system default of its direction.
func SetDefault(ctx context.Context, id string) error {
	direction, name, err := parseDeviceID(id)
	if err != nil {
		return err
	}
	return runControl(ctx, controlTimeout, pactl, defaultArgs(direction, name)...)
}
