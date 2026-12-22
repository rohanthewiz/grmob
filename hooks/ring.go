package hooks

import (
	"time"

	"github.com/rohanthewiz/grmob/core"
)

// ring is the noise an unanswered alarm or timer makes in the app: a sound
// through core's audio player, a pulse from the motor, or both. UseAlarms and
// UseTimer share it, so the two ring alike.
//
//	start ──▶ keep, once a second ──▶ stop
//
// It holds no state. When the ringing began belongs to the hook, which passes
// it to keep. Every call goes out through core and does nothing with no host
// attached, which is what lets the hooks' checks be tested by calling them.
type ring struct {
	sound   core.AudioTrack // no URL: no sound
	haptics bool
}

// start begins the noise.
func (r ring) start() {
	if r.sound.URL != "" {
		core.AudioLoad(r.sound, core.AudioAutoplay(true))
	}
	if r.haptics {
		core.Haptic(core.HapticHeavy)
	}
}

// keep is the once-a-second upkeep: restart the sound when it ends (core's
// player does not loop), and pulse every other second.
func (r ring) keep(since, now time.Time) {
	if r.sound.URL != "" && core.CurrentAudioStatus().State == core.AudioEnded {
		core.AudioPlay()
	}
	if r.haptics && int(now.Sub(since).Seconds())%2 == 0 {
		core.Haptic(core.HapticHeavy)
	}
}

// stop ends the sound. A pulse is a single short effect with nothing to stop.
func (r ring) stop() {
	if r.sound.URL != "" {
		core.AudioStop()
	}
}

// ringForOrDefault is how long an unanswered ring lasts: d, or 10 minutes.
func ringForOrDefault(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return 10 * time.Minute
}
