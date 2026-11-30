package main

import (
	"fmt"
	"runtime"
	"strings"
)

// Devices: which Android device -install targets, and which ABI or simulator
// slice -fast binds (plan C4, N-141).
//
// `grmob android -install` used to learn there was no device at `adb
// install`, after the bind and the Gradle build — the same late failure `grmob
// ios -run` had before it gained its booted-simulator preflight. And with two
// devices attached adb refuses to choose ("more than one device/emulator"),
// again only at the end. So the device is settled first, from one `adb
// devices -l`, and every later adb call names it with -s.

// adbDevice is one row of `adb devices -l`.
type adbDevice struct {
	serial string
	state  string // "device" when usable; "unauthorized", "offline", …
	model  string // from the model: field, when adb reports it
}

// parseADBDevices reads `adb devices -l`:
//
//	List of devices attached
//	emulator-5554   device product:sdk_gphone64_arm64 model:sdk_gphone64_arm64 device:emu64a transport_id:1
//	R5CX20ABCDE     unauthorized usb:1-1 transport_id:2
//
// The header, blank lines and the daemon's "* daemon started" chatter are
// skipped.
func parseADBDevices(out string) []adbDevice {
	var devs []adbDevice
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "List of devices") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		d := adbDevice{serial: f[0], state: f[1]}
		for _, kv := range f[2:] {
			if m, ok := strings.CutPrefix(kv, "model:"); ok {
				d.model = m
			}
		}
		devs = append(devs, d)
	}
	return devs
}

// describe is a device as a person would recognise it in a list.
func (d adbDevice) describe() string {
	s := d.serial
	if d.model != "" {
		s += " (" + strings.ReplaceAll(d.model, "_", " ") + ")"
	}
	if d.state != "device" {
		s += " — " + d.state + stateHint(d.state)
	}
	return s
}

func stateHint(state string) string {
	switch state {
	case "unauthorized":
		return ": accept the USB debugging prompt on the device"
	case "offline":
		return ": reconnect it, or run `adb kill-server`"
	}
	return ""
}

// pickDevice chooses the device -install targets: the one named (by -s or
// ANDROID_SERIAL, which adb itself honours), else the only usable one. Every
// failure lists what adb sees, since that is what the fix depends on.
func pickDevice(devs []adbDevice, want string) (adbDevice, error) {
	list := func() string {
		if len(devs) == 0 {
			return "adb lists no devices. Start an emulator (Android Studio → Device Manager) or connect a phone with USB debugging on."
		}
		var b strings.Builder
		b.WriteString("adb lists:")
		for _, d := range devs {
			b.WriteString("\n  ")
			b.WriteString(d.describe())
		}
		return b.String()
	}
	if want != "" {
		for _, d := range devs {
			if d.serial == want {
				if d.state != "device" {
					return adbDevice{}, fmt.Errorf("device %s is %s%s", want, d.state, stateHint(d.state))
				}
				return d, nil
			}
		}
		return adbDevice{}, fmt.Errorf("no device %s is connected.\n%s", want, list())
	}
	var ready []adbDevice
	for _, d := range devs {
		if d.state == "device" {
			ready = append(ready, d)
		}
	}
	switch len(ready) {
	case 1:
		return ready[0], nil
	case 0:
		return adbDevice{}, fmt.Errorf("-install needs a connected device or a running emulator, and none is ready.\n%s", list())
	}
	return adbDevice{}, fmt.Errorf("more than one device is connected; name one with -s <serial>.\n%s", list())
}

// gomobileArch maps an Android ABI (ro.product.cpu.abi) to the architecture
// name gomobile's -target takes.
func gomobileArch(abi string) (string, bool) {
	switch strings.TrimSpace(abi) {
	case "arm64-v8a":
		return "arm64", true
	case "armeabi-v7a", "armeabi":
		return "arm", true
	case "x86_64":
		return "amd64", true
	case "x86":
		return "386", true
	}
	return "", false
}

// simulatorArch is the architecture of the iOS Simulator on this Mac, which
// runs natively: arm64 on Apple silicon, amd64 on Intel. It is returned in
// gomobile's spelling and Xcode's (ARCHS), which differ for Intel.
//
// runtime.GOARCH is this command's architecture, which is the Mac's unless
// it runs under Rosetta — and then the simulator would run under it too.
func simulatorArch() (gomobile, xcode string) {
	if runtime.GOARCH == "amd64" {
		return "amd64", "x86_64"
	}
	return "arm64", "arm64"
}
