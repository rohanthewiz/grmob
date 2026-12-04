package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The native targets.
//
// Both follow the same five steps, and the order is chosen so that the fast,
// certain failures come before the slow ones:
//
//	1. prerequisites   doctor's table for the target; stop with its remedies
//	2. shell           copy grmob's android/ or ios/ into the app, once
//	3. gomobile        build gomobile + gobind from the app's module graph
//	4. bind            gomobile bind grmob/mobile + ./app → .aar / .xcframework
//	5. platform build  Gradle assembleDebug / xcodegen + xcodebuild
//
// Step 2 is the only one that writes files the app owns. The shells are
// copied rather than built in place because an app has to be able to change
// them — its name, its icon, the permissions it declares — and the module
// cache is read-only. After the first copy, step 2 syncs the renderer's
// sources (grmob's, not the app's) with go.mod's grmob on every build, and
// notes when the rest of the shell has moved on; `grmob upgrade` brings those
// changes in without overwriting the app's edits. shell.go has the split.
//
// Step 4 is skipped when nothing it reads has changed since the last bind
// (bind.go), and -fast narrows it to the one ABI a debug loop runs on.

// shellRecord is the file, inside a vendored shell, naming the grmob it was
// copied from.
const shellRecord = ".grmob-shell"

// shellSpec describes one platform shell in the grmob module.
type shellSpec struct {
	dir string // "android" or "ios", both in grmob and in the app

	// skip lists slash-separated paths, relative to dir, that are not copied:
	// build state that exists in a working checkout (a -replace points at
	// one), the repository's own verification harnesses, and the shell's
	// build.sh, which binds grmob's demo app from grmob's root and would be
	// wrong in an app.
	skip []string

	// executable lists files that must be runnable. The module cache stores
	// every file read-only and without an execute bit, so modes are restated
	// here rather than copied.
	executable []string

	// runtime is the slash path, relative to dir, of the renderer's sources:
	// grmob's, not the app's, and synced on every build rather than copied
	// once. See shell.go for the split and why.
	runtime string
}

var androidShell = shellSpec{
	dir:        "android",
	skip:       []string{".gradle", ".kotlin", ".idea", "build", "app/build", "app/libs", "local.properties", "verify", "device", "build.sh"},
	executable: []string{"gradlew"},
	runtime:    "app/src/main/java/com/grmob/runtime",
}

// GrMobUITests is skipped as well: those tests drive grmob's demo app
// (examples/mobileapp) by its labels, so in any other app they fail on the first
// lookup. iosPatches removes the target that builds them.
var iosShell = shellSpec{
	dir:     "ios",
	skip:    []string{"build", "Frameworks", "GrMobApp.xcodeproj", "DerivedData", "xcuserdata", "verify", "build.sh", "GrMob/Info.plist", "GrMobUITests"},
	runtime: "GrMob/Runtime",
}

// patch rewrites one file of a freshly copied shell. Each is anchored on a
// literal that must occur exactly once, and fails rather than guessing when it
// does not: a shell whose anchor moved is a grmob release this command was not
// written against, and TestShellPatchesStillApply holds the anchors to grmob's
// own shells so that is caught in this repository, not on someone's build.
type patch struct {
	file  string // relative to the shell dir
	apply func(string) (string, error)
}

// replaceOnce returns a patch function replacing the single occurrence of old.
func replaceOnce(old, new string) func(string) (string, error) {
	return func(s string) (string, error) {
		if n := strings.Count(s, old); n != 1 {
			return "", fmt.Errorf("expected exactly one %q, found %d", old, n)
		}
		return strings.Replace(s, old, new, 1), nil
	}
}

// insertLineBefore returns a patch function inserting line above the single
// line containing anchor, at that line's indentation — which is how a key is
// added to a YAML mapping without parsing YAML.
func insertLineBefore(anchor, line string) func(string) (string, error) {
	return func(s string) (string, error) {
		lines := strings.Split(s, "\n")
		at, err := uniqueLine(lines, func(l string) bool { return strings.Contains(l, anchor) }, anchor)
		if err != nil {
			return "", err
		}
		indent := lines[at][:len(lines[at])-len(strings.TrimLeft(lines[at], " \t"))]
		lines = append(lines[:at], append([]string{indent + line}, lines[at:]...)...)
		return strings.Join(lines, "\n"), nil
	}
}

// replaceLine returns a patch function replacing the single line containing
// anchor with line, at that line's indentation. Used where the value after a
// YAML key is the demo's own prose and differs in every key, so no literal
// short of the whole line would anchor it.
func replaceLine(anchor, line string) func(string) (string, error) {
	return func(s string) (string, error) {
		lines := strings.Split(s, "\n")
		at, err := uniqueLine(lines, func(l string) bool { return strings.Contains(l, anchor) }, anchor)
		if err != nil {
			return "", err
		}
		indent := lines[at][:len(lines[at])-len(strings.TrimLeft(lines[at], " \t"))]
		lines[at] = indent + line
		return strings.Join(lines, "\n"), nil
	}
}

// removeLines returns a patch function deleting a run of lines: from the single
// line whose trimmed text starts with from, through the first line at or after
// it whose trimmed text starts with through.
//
// Prefix-of-trimmed rather than contains, because the runs this removes are
// YAML blocks whose keys also appear inside comments ("test:" is in "smoke
// test: drives…"); a key starts its line and a mention in prose does not.
func removeLines(from, through string) func(string) (string, error) {
	return func(s string) (string, error) {
		lines := strings.Split(s, "\n")
		starts := func(prefix string) func(string) bool {
			return func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), prefix) }
		}
		at, err := uniqueLine(lines, starts(from), from)
		if err != nil {
			return "", err
		}
		end := -1
		for i := at; i < len(lines); i++ {
			if starts(through)(lines[i]) {
				end = i
				break
			}
		}
		if end < 0 {
			return "", fmt.Errorf("no line starting %q after the line starting %q", through, from)
		}
		return strings.Join(append(lines[:at], lines[end+1:]...), "\n"), nil
	}
}

// uniqueLine finds the one line match accepts, naming what it looked for when
// there is none or more than one.
func uniqueLine(lines []string, match func(string) bool, what string) (int, error) {
	at := -1
	for i, l := range lines {
		if match(l) {
			if at >= 0 {
				return -1, fmt.Errorf("expected one line matching %q, found several", what)
			}
			at = i
		}
	}
	if at < 0 {
		return -1, fmt.Errorf("no line matches %q", what)
	}
	return at, nil
}

// urlScheme is the private URL scheme an app claims for core.OpenURL's inbound
// half: its application ID in lower case, e.g. com.example.hello.
//
// The shells claim "grmob", which is right for grmob's demo and wrong for
// every app copied from it — two installed apps claiming one scheme is a
// conflict the OS resolves arbitrarily, so a link meant for one opens the
// other. A reverse-DNS scheme is the form Apple recommends for exactly that
// reason, and an ID that passed validateID (letters and digits, each segment
// starting with a letter) is already a valid RFC 3986 scheme. Lower case
// because Android matches schemes case-sensitively and expects them lowered.
func urlScheme(cfg appConfig) string { return strings.ToLower(cfg.ID) }

// androidPatches set the app's identity in the Android shell. The
// applicationId, the launcher label and the deep-link scheme change: the Gradle
// namespace (and the Kotlin package) stays com.grmob.app, because it names the
// shell's own classes, not the app, and Android allows the two to differ.
//
// The permission declarations are left as they are, with one exception.
// Android declarations carry no user-facing text, and removing one makes
// permission.Request answer "unavailable" for it — a build-time fact an app
// should choose to create, not inherit from a scaffold. The exception is
// USE_FULL_SCREEN_INTENT (permission.Alarms), which runs the other way: Play
// asks every app that declares it to justify it, and grants it only to alarm
// clocks and calling apps, so an app has to choose to have it. It is removed
// unless grmob.json says "alarms": true (see appConfig.Alarms).
func androidPatches(cfg appConfig) []patch {
	patches := []patch{
		{"app/build.gradle", replaceOnce(`applicationId = "com.grmob.app"`, `applicationId = "`+cfg.ID+`"`)},
		{"app/src/main/AndroidManifest.xml", replaceOnce(`android:label="GrMob"`, `android:label="`+xmlEscape(cfg.Name)+`"`)},
		{"app/src/main/AndroidManifest.xml", replaceOnce(`<data android:scheme="grmob" />`, `<data android:scheme="`+urlScheme(cfg)+`" />`)},
		// The comment above the filter shows an adb line opening a tutorial
		// lesson. In the app it has to name the app's scheme, or the example
		// launches whichever installed app still claims grmob://. The lesson
		// path is the demo's, so it goes too.
		{"app/src/main/AndroidManifest.xml", replaceOnce(`-d "grmob://lesson/4.12"`, `-d "`+urlScheme(cfg)+`://"`)},
	}
	if !cfg.Alarms {
		// The comment above the declaration goes with it: it explains a line
		// the app no longer has.
		patches = append(patches, patch{"app/src/main/AndroidManifest.xml",
			removeLines("<!-- permission.Alarms", `<uses-permission android:name="`+fullScreenIntent+`" />`)})
	}
	return patches
}

// fullScreenIntent is the Android permission behind permission.Alarms.
const fullScreenIntent = "android.permission.USE_FULL_SCREEN_INTENT"

// iosUsageKeys are the permission prompts' usage descriptions in project.yml,
// and what the app is said to use for each.
//
// The shell's own strings describe grmob's demo ("Demonstrates
// permission.Microphone. Nothing is recorded or stored."), which is a false
// sentence in someone else's app and the one piece of shell text a user reads
// in a system dialog. The keys themselves stay: iOS terminates an app that
// requests a permission whose key is missing, so dropping them would turn
// permission.Request into a crash rather than a prompt. The replacement names
// the app and the capability and nothing more, since only the app knows why it
// asks; docs/platforms/native.md says to rewrite them before shipping.
var iosUsageKeys = []struct{ key, use string }{
	{"NSCameraUsageDescription", "the camera"},
	{"NSMicrophoneUsageDescription", "the microphone"},
	{"NSLocationWhenInUseUsageDescription", "your location"},
	{"NSPhotoLibraryUsageDescription", "your photo library"},
}

// alarmKitUsageKey is the Info.plist key AlarmKit requires (permission.Alarms).
const alarmKitUsageKey = "NSAlarmKitUsageDescription"

// iosPatches set the app's identity in project.yml. The target stays
// GrMobApp (it names the Xcode target and scheme this command builds); the
// launcher label is CFBundleDisplayName, which is what iOS shows under the
// icon.
//
// Beyond identity, three things the demo carries are made the app's own or
// taken out: the deep-link scheme (see urlScheme), the usage descriptions (see
// iosUsageKeys), and the GrMobUITests target, whose sources iosShell does not
// copy — xcodegen fails on a target with a missing source directory, and the
// GrMobApp scheme's test action names that target, so both go.
//
//	project.yml, before                   after
//	targets:                              targets:
//	  GrMobApp: …                           GrMobApp: …
//	  # Simulator smoke test: …           schemes:
//	  GrMobUITests: …                       GrMobApp:
//	schemes:                                  build:
//	  GrMobApp:                                 targets:
//	    build:                                    GrMobApp: all
//	      targets:
//	        GrMobApp: all
//	        GrMobUITests: [test]
//	    test:
//	      targets:
//	        - GrMobUITests
func iosPatches(cfg appConfig) []patch {
	patches := []patch{
		{"project.yml", replaceOnce("PRODUCT_BUNDLE_IDENTIFIER: com.grmob.demo", "PRODUCT_BUNDLE_IDENTIFIER: "+cfg.ID)},
		// strconv.Quote output is a valid YAML double-quoted scalar.
		{"project.yml", insertLineBefore("UILaunchScreen: {}", "CFBundleDisplayName: "+strconv.Quote(cfg.Name))},
		{"project.yml", replaceOnce("CFBundleURLName: com.grmob.deeplink", "CFBundleURLName: "+cfg.ID+".deeplink")},
		{"project.yml", replaceOnce("CFBundleURLSchemes: [grmob]", "CFBundleURLSchemes: ["+urlScheme(cfg)+"]")},
		// The comment above the URL types names the scheme twice, once in prose
		// and once in a simctl line opening a tutorial lesson. Both have to
		// name the app's scheme, or the example opens another app. The lesson
		// path is the demo's, so it goes too.
		{"project.yml", replaceOnce("OS hands it grmob:// links.", "OS hands it "+urlScheme(cfg)+":// links.")},
		{"project.yml", replaceOnce(`openurl booted "grmob://lesson/4.12"`, `openurl booted "`+urlScheme(cfg)+`://"`)},
	}
	for _, u := range iosUsageKeys {
		patches = append(patches, patch{"project.yml",
			replaceLine(u.key+":", u.key+": "+strconv.Quote(cfg.Name+" uses "+u.use+" when you allow it."))})
	}
	// AlarmKit's usage key is the app's to choose (see appConfig.Alarms): kept
	// and rewritten for an app that rings alarms, removed with its comment for
	// every other. Removing it is safe where removing the others is not: the
	// iOS shell checks for the key before it asks (Permissions.swift), and
	// answers permission.Alarms "unavailable" without it rather than crashing.
	if cfg.Alarms {
		patches = append(patches, patch{"project.yml",
			replaceLine(alarmKitUsageKey+":", alarmKitUsageKey+": "+strconv.Quote(cfg.Name+" rings the alarms you set, even when your phone is locked or silenced."))})
	} else {
		patches = append(patches, patch{"project.yml",
			removeLines("# permission.Alarms", alarmKitUsageKey+":")})
	}
	// Order matters for the last one: "GrMobUITests: [test]" is only unique by
	// its full text, and the target block removed first is the other line
	// starting "GrMobUITests:".
	return append(patches,
		patch{"project.yml", removeLines("# Simulator smoke test", "- target: GrMobApp")},
		patch{"project.yml", removeLines("GrMobUITests: [test]", "GrMobUITests: [test]")},
		patch{"project.yml", removeLines("test:", "- GrMobUITests")},
	)
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(s)
}

// --- android ---------------------------------------------------------------

func cmdAndroid(args []string) error {
	fset := flag.NewFlagSet("android", flag.ContinueOnError)
	install := fset.Bool("install", false, "install the APK on the connected device or emulator and launch it")
	serial := fset.String("s", "", "with -install, the device to install on, by its `adb devices` serial (default: $ANDROID_SERIAL, else the only device)")
	fast := fset.Bool("fast", false, "bind one ABI instead of four: the -install device's, else arm64")
	rebind := fset.Bool("rebind", false, "bind even when nothing the bind reads has changed since the last bind")
	refresh := fset.Bool("refresh", false, "copy grmob's Android shell over android/ again (overwrites edits to copied files)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if *serial != "" && !*install {
		return errors.New("-s names the device -install installs on; add -install")
	}

	root, cfg, err := appContext()
	if err != nil {
		return err
	}

	fmt.Println("Checking Android prerequisites…")
	checks, env := androidProbe(root)
	if err := blocking(checks); err != nil {
		return fmt.Errorf("the Android target is not ready on this machine:\n%v\n\n(`grmob doctor` shows every target)", err)
	}
	adb := filepath.Join(env.sdk, "platform-tools", "adb")
	if *install && !fileExists(adb) {
		return errors.New("-install needs adb: install \"Android SDK Platform-Tools\" from the SDK Manager")
	}

	// The device is settled before the slow steps, as `grmob ios -run` does
	// for its simulator: no device, an unauthorized one, or two with none
	// named are all certain failures that used to surface at `adb install`,
	// after the bind and the Gradle build.
	var device adbDevice
	if *install {
		listing, err := output(root, adb, "devices", "-l")
		if err != nil {
			return fmt.Errorf("listing devices: %w", err)
		}
		want := *serial
		if want == "" {
			want = os.Getenv("ANDROID_SERIAL")
		}
		if device, err = pickDevice(parseADBDevices(listing), want); err != nil {
			return err
		}
		fmt.Printf("Device: %s\n", device.describe())
	}

	// -fast binds the one ABI the APK will run on. With -install that is the
	// device's own (an x86_64 emulator on an Intel Mac, arm64 nearly
	// everywhere else); without, arm64, which every current phone is. An APK
	// built this way does not run on a device of another ABI, which is why it
	// is a flag and not the default.
	target := "android"
	if *fast {
		arch := "arm64"
		if *install {
			abi, err := output(root, adb, "-s", device.serial, "shell", "getprop", "ro.product.cpu.abi")
			if a, ok := gomobileArch(abi); err == nil && ok {
				arch = a
			}
		}
		target += "/" + arch
	}

	shell := filepath.Join(root, androidShell.dir)
	if err := vendorShell(root, androidShell, androidPatches(cfg), *refresh); err != nil {
		return err
	}

	path, err := ensureGomobile(root)
	if err != nil {
		return err
	}

	fmt.Printf("Binding the app (gomobile, %s)…\n", target)
	aar := filepath.Join(shell, "app", "libs", "grmob.aar")
	if err := os.MkdirAll(filepath.Dir(aar), 0o755); err != nil {
		return err
	}
	packages := []string{grmobModule + "/mobile", "./app"}
	bind := []string{"bind", "-target=" + target, "-androidapi", "24", "-o", aar}
	bind = append(bind, ldflags()...)
	bind = append(bind, packages...)
	// The NDK compiles the cgo half of the runtime, so a different one is a
	// different output. gomobile picks among the installed NDKs itself (see
	// the NDK check), so the set installed is what is keyed.
	ndk := env.ndk
	if ndk == "" {
		ndk = strings.Join(subdirs(filepath.Join(env.sdk, "ndk")), ",")
	}
	if err := runBind(root, append(env.env(), path), bindSpec{
		goos: "android", tags: []string{"android"}, args: bind, packages: packages,
		out: aar, extra: []string{"ndk " + ndk},
	}, *rebind); err != nil {
		return err
	}

	fmt.Println("Assembling the APK (Gradle; the first run downloads Gradle and the Android dependencies)…")
	// `sh gradlew` rather than ./gradlew: it runs even where the execute bit
	// was lost, e.g. a shell committed from a filesystem that dropped it.
	if err := run(shell, env.env(), "sh", "gradlew", "assembleDebug"); err != nil {
		return err
	}
	apk := filepath.Join(shell, "app", "build", "outputs", "apk", "debug", "app-debug.apk")
	fmt.Printf("\nAPK: %s\n", apk)

	if !*install {
		fmt.Println("Install it with -install, or open android/ in Android Studio and press Run.")
		return nil
	}
	if err := run(root, nil, adb, "-s", device.serial, "install", "-r", apk); err != nil {
		return fmt.Errorf("%w\n(is %s still connected? `adb devices` lists them)", err, device.serial)
	}
	// The activity class keeps the shell's namespace; only the application
	// ID is the app's. See androidPatches.
	return run(root, nil, adb, "-s", device.serial, "shell", "am", "start", "-n", cfg.ID+"/com.grmob.app.MainActivity")
}

// --- ios -------------------------------------------------------------------

func cmdIOS(args []string) error {
	fset := flag.NewFlagSet("ios", flag.ContinueOnError)
	open := fset.Bool("open", false, "open the Xcode project after building")
	launch := fset.Bool("run", false, "install and launch the app on the booted iOS Simulator")
	fast := fset.Bool("fast", false, "bind and build only this Mac's simulator architecture (no device slice)")
	rebind := fset.Bool("rebind", false, "bind even when nothing the bind reads has changed since the last bind")
	refresh := fset.Bool("refresh", false, "copy grmob's iOS shell over ios/ again (overwrites edits to copied files)")
	if err := fset.Parse(args); err != nil {
		return err
	}

	root, cfg, err := appContext()
	if err != nil {
		return err
	}

	fmt.Println("Checking iOS prerequisites…")
	checks := iosChecks()
	if err := blocking(checks); err != nil {
		return fmt.Errorf("the iOS target is not ready on this machine:\n%v\n\n(`grmob doctor` shows every target)", err)
	}

	// -run needs a booted simulator, and without one the failure used to come
	// at `simctl install`, after the bind and the build: minutes in, for a
	// fact that was knowable before the first step. So ask first. A listing
	// that itself fails (an older simctl, an odd Xcode state) does not block:
	// the install step still reports the same hint, just later.
	if *launch {
		if n, err := bootedSimulators(); err == nil && n == 0 {
			return errors.New("-run needs a booted iOS Simulator and none is booted.\n" +
				"Boot one with `open -a Simulator` (or `xcrun simctl boot <device>`) and run this again,\n" +
				"or drop -run to build without installing.")
		}
	}

	shell := filepath.Join(root, iosShell.dir)
	if err := vendorShell(root, iosShell, iosPatches(cfg), *refresh); err != nil {
		return err
	}

	path, err := ensureGomobile(root)
	if err != nil {
		return err
	}

	// The full bind makes the device slice (for Xcode's Run on a phone) and
	// both simulator architectures. The command itself only ever builds for
	// the simulator, so -fast binds the one simulator slice this Mac runs and
	// tells xcodebuild to build that architecture alone — a generic simulator
	// destination otherwise builds arm64 and x86_64 and fails to link the
	// missing slice.
	target, slices := "ios,iossimulator", "device + simulator slices"
	var archs []string
	if *fast {
		g, x := simulatorArch()
		target, slices = "iossimulator/"+g, "simulator "+g+" only"
		archs = []string{"ARCHS=" + x}
	}
	fmt.Printf("Binding the app (gomobile, iOS %s)…\n", slices)
	xcframework := filepath.Join(shell, "Frameworks", "GrMob.xcframework")
	packages := []string{grmobModule + "/mobile", "./app"}
	bind := []string{"bind", "-target=" + target, "-o", xcframework}
	bind = append(bind, ldflags()...)
	bind = append(bind, packages...)
	// The Xcode in use compiles the cgo half, so its version is an input.
	var xcode string
	for _, c := range checks {
		if c.item == "Xcode" {
			xcode = c.detail
		}
	}
	if err := runBind(root, []string{path}, bindSpec{
		goos: "ios", tags: []string{"ios"}, args: bind, packages: packages,
		out: xcframework, extra: []string{"xcode " + xcode},
	}, *rebind); err != nil {
		return err
	}

	fmt.Println("Generating the Xcode project…")
	if err := run(shell, nil, "xcodegen", "generate"); err != nil {
		return err
	}

	// A simulator build proves the whole chain links — Swift shell, Go
	// framework, generated project — without needing a signing identity,
	// which a device build does and a first run should not.
	fmt.Println("Building for the iOS Simulator…")
	build := []string{
		"-project", "GrMobApp.xcodeproj", "-scheme", "GrMobApp", "-configuration", "Debug",
		"-destination", "generic/platform=iOS Simulator", "-derivedDataPath", "build",
	}
	build = append(build, archs...)
	if err := run(shell, nil, "xcodebuild", append(build, "-quiet", "build")...); err != nil {
		return err
	}
	app := filepath.Join(shell, "build", "Build", "Products", "Debug-iphonesimulator", "GrMobApp.app")
	fmt.Printf("\nApp: %s\n", app)

	// -run is -install's counterpart on Android: the two simctl steps, against
	// whichever simulator is booted. "booted" rather than a device name,
	// because picking one would mean choosing a model and runtime the user may
	// not have installed, and booting one is slow enough that doing it
	// silently looks like a hang. With none booted the preflight above has
	// already stopped the command; the hint on the install error covers a
	// simulator shut down during the build, or a listing that could not be read.
	if *launch {
		if err := run(root, nil, "xcrun", "simctl", "install", "booted", app); err != nil {
			return fmt.Errorf("%w\n(is a simulator booted? `xcrun simctl list devices booted` lists them; `open -a Simulator` boots one)", err)
		}
		if err := run(root, nil, "xcrun", "simctl", "launch", "booted", cfg.ID); err != nil {
			return err
		}
	} else {
		fmt.Printf("Run it on a booted simulator with -run, or:\n  xcrun simctl install booted %q && xcrun simctl launch booted %s\n", app, cfg.ID)
	}

	if *open {
		if *fast {
			fmt.Println("Note: -fast bound the simulator slice only. To run on a phone from Xcode, build once without -fast.")
		}
		return run(root, nil, "open", filepath.Join(shell, "GrMobApp.xcodeproj"))
	}
	fmt.Println("Or open ios/GrMobApp.xcodeproj in Xcode (-open) to run on a device.")
	return nil
}

// bootedSimulators counts the simulators simctl reports as booted.
func bootedSimulators() (int, error) {
	out, err := output("", "xcrun", "simctl", "list", "devices", "booted", "-j")
	if err != nil {
		return 0, err
	}
	return countBooted([]byte(out))
}

// countBooted reads `simctl list devices booted -j`, which groups devices by
// runtime:
//
//	{"devices": {"com.apple.CoreSimulator.SimRuntime.iOS-26-5": [ {…}, … ]}}
//
// The JSON form rather than the text table because the table's layout ("-- iOS
// 26.5 --" headings, "(Booted)" suffixes) is presentation, and an empty runtime
// group still prints its heading. Each device's state is checked as well as
// counted: the "booted" filter is simctl's, and trusting it alone would make an
// unfiltered listing passed here by mistake read as every device booted.
func countBooted(listing []byte) (int, error) {
	var parsed struct {
		Devices map[string][]struct {
			State string `json:"state"`
		} `json:"devices"`
	}
	if err := json.Unmarshal(listing, &parsed); err != nil {
		return 0, fmt.Errorf("reading simctl's device list: %w", err)
	}
	n := 0
	for _, devices := range parsed.Devices {
		for _, d := range devices {
			if d.State == "Booted" {
				n++
			}
		}
	}
	return n, nil
}

// --- shared steps ----------------------------------------------------------

// appContext finds the app root and reads its grmob.json.
func appContext() (string, appConfig, error) {
	root, err := findAppRoot()
	if err != nil {
		return "", appConfig{}, err
	}
	cfg, err := readConfig(root)
	return root, cfg, err
}

// ldflags passes LDFLAGS through to gomobile's Go linker, as grmob's own
// build scripts do, so an app can bake in build-time settings with -X.
// Nothing is passed when it is empty: gomobile rejects an empty -ldflags.
func ldflags() []string {
	if v := os.Getenv("LDFLAGS"); v != "" {
		return []string{"-ldflags", v}
	}
	return nil
}

// vendorShell makes sure the app has the platform shell, copying it from the
// resolved grmob module when it is absent or when refresh asks, and keeping
// the runtime part of an existing one in step with go.mod's grmob.
//
//	android/ missing              → copy, patch, keep a pristine copy, record
//	android/ present, recorded    → sync the runtime directory; note when the
//	                                app-owned files have moved on upstream
//	                                (`grmob upgrade` brings the changes in)
//	android/ present, no record   → leave it all; the app made or adopted it by hand
//	-refresh                      → copy over, patch, re-record (overwrites edits)
func vendorShell(root string, spec shellSpec, patches []patch, refresh bool) error {
	dst := filepath.Join(root, spec.dir)
	src, err := grmobDir(root)
	if err != nil {
		return err
	}
	version, err := grmobVersion(root)
	if err != nil {
		return err
	}

	if !fileExists(dst) || refresh {
		fmt.Printf("Copying grmob's %s shell into %s/ (from %s)…\n", spec.dir, spec.dir, version)
		return installShell(filepath.Join(src, spec.dir), dst, version, spec, patches)
	}

	stamp, recorded, err := readStamp(dst)
	if err != nil || !recorded {
		return err
	}
	files, err := renderShell(filepath.Join(src, spec.dir), spec, patches, false)
	if err != nil {
		return err
	}
	return followShell(dst, version, stamp, files, spec)
}

// followShell is vendorShell for a recorded shell once go.mod's grmob is
// rendered: sync the runtime, complete or refresh the record where nothing
// needs bringing in, and otherwise say what does.
func followShell(dst, version string, stamp shellStamp, files shellFiles, spec shellSpec) error {
	changes, err := syncRuntime(dst, files, spec, false)
	if err != nil {
		return fmt.Errorf("syncing %s/%s with grmob %s: %w", spec.dir, spec.runtime, version, err)
	}
	printRuntimeChanges(spec, version, changes)

	if stamp, err = migrateStamp(dst, stamp, version, files, spec); err != nil {
		return err
	}
	if stamp.hash == appOwnedHash(files, spec) {
		return nil
	}
	// Moved on: say which files and how to bring them in, and build anyway.
	// The app-owned files are the app's to change, so nothing here writes
	// them; the renderer, which is what has to match the Go side, was synced
	// above.
	changed, againstBase, err := shellDrift(dst, files, spec)
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		// Nothing to bring in after all: an old record (no hash, or one from
		// a replace directory) over files that are already what grmob makes.
		// Record that, so the comparison is exact from here on; without a
		// pristine copy, the app's files are it, since they equal the render.
		if !againstBase {
			if err := writeBase(dst, files, spec); err != nil {
				return err
			}
		}
		stamp = shellStamp{version: version, hash: appOwnedHash(files, spec)}
		return os.WriteFile(filepath.Join(dst, shellRecord), stamp.encode(), 0o644)
	}
	what := "grmob changed"
	if !againstBase {
		what = "differ from grmob's (your edits, grmob's changes, or both: there is no pristine copy to tell)"
	}
	fmt.Printf("\nnote: %s/ was copied from grmob %s. In the shell grmob %s makes for this app,\n"+
		"%d file(s) %s: %s.\n"+
		"Your copies are kept. To see the changes, and bring in those that do not collide with your edits:\n"+
		"  go tool grmob upgrade -diff %s\n"+
		"  go tool grmob upgrade %s\n\n",
		spec.dir, stamp.version, version, len(changed), what, listSome(changed, 3), spec.dir, spec.dir)
	return nil
}

// installShell copies the shell at src to dst, applies the app's identity
// patches, and writes the record and the pristine copy. Every step happens in
// a staging directory beside dst, so dst only ever holds a patched shell.
//
// # Why stage
//
// It used to copy straight into dst and patch afterwards (plan R9g). An
// interrupted copy (a Ctrl-C, a full disk, a patch that did not match) left
// dst existing with no record. The next run reads that as "present, no record,
// the app made or adopted it by hand", leaves it alone, and builds grmob's
// demo identity: an app installed as com.grmob.app. Now:
//
//	staging = <root>/.android-partial-XXXX   copy, patch, record, all here
//	dst absent  → rename(staging, dst)       one step: no half-made android/
//	dst present → copy staging over dst      -refresh: every file arrives patched
//
// A refresh merges rather than renames, because the app's own files in its
// shell (signing config, local.properties, build output) must survive it, as
// they did before. An interrupted merge leaves a mix of old and new files,
// all patched, under the old record, so the next build's hash check still
// notes that the shell differs.
//
// A refresh is "take grmob's shell", so it also deletes what grmob has
// dropped since the last copy: the files the old pristine copy lists and the
// new render does not, and any runtime file grmob no longer has. Files the
// app added itself are in neither list and are never touched.
//
// A staging directory left by a run that was killed outright is removed at
// the start of the next one.
func installShell(src, dst, version string, spec shellSpec, patches []patch) error {
	// Rendering first means a patch that does not apply fails before
	// anything is written, staging included.
	files, err := renderShell(src, spec, patches, false)
	if err != nil {
		return err
	}
	stamp := shellStamp{version: version, hash: appOwnedHash(files, spec)}

	parent, base := filepath.Dir(dst), filepath.Base(dst)
	stale, _ := filepath.Glob(filepath.Join(parent, "."+base+"-partial-*"))
	// writeBase's own staging, inside dst, from a killed run.
	more, _ := filepath.Glob(filepath.Join(dst, shellBaseDir+"-*"))
	for _, dir := range append(stale, more...) {
		_ = os.RemoveAll(dir)
	}
	staging, err := os.MkdirTemp(parent, "."+base+"-partial-")
	if err != nil {
		return err
	}
	// After the rename staging no longer exists, and RemoveAll of a missing
	// path is nil, so this is only ever cleanup of a failed run.
	defer os.RemoveAll(staging)

	for _, rel := range files.sortedPaths() {
		if err := writeShellFile(staging, rel, files[rel]); err != nil {
			return err
		}
	}
	for rel, f := range files.appOwned(spec) {
		if err := writeShellFile(filepath.Join(staging, shellBaseDir), rel, f); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(staging, shellRecord), stamp.encode(), 0o644); err != nil {
		return err
	}

	if !fileExists(dst) {
		return os.Rename(staging, dst)
	}

	// What grmob copied last time, read before the pristine copy is replaced:
	// it is how a file grmob has since dropped is told from one the app added.
	oldBase, err := readTree(filepath.Join(dst, shellBaseDir))
	if err != nil {
		return err
	}
	// The record is merged last of all: copyTree walks in lexical order, so
	// copying it separately is what guarantees an interrupted merge keeps
	// the old record rather than claiming the new version early.
	if err := os.Remove(filepath.Join(staging, shellRecord)); err != nil {
		return err
	}
	if err := swapDir(filepath.Join(staging, shellBaseDir), filepath.Join(dst, shellBaseDir)); err != nil {
		return err
	}
	if err := copyTree(staging, dst, spec); err != nil {
		return err
	}
	for _, rel := range oldBase.sortedPaths() {
		if _, ok := files[rel]; !ok {
			if err := removeAndPrune(dst, rel); err != nil {
				return err
			}
		}
	}
	if _, err := syncRuntime(dst, files, spec, false); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dst, shellRecord), stamp.encode(), 0o644)
}

// copyTree copies src to dst, skipping spec.skip and restating file modes.
func copyTree(src, dst string, spec shellSpec) error {
	skipped := spec.skipped
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != "." && skipped(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil // no symlinks or devices in a shell; nothing to follow
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		// Remove first: a -refresh over a file copied from the read-only
		// module cache by an older version of this command may lack write
		// permission.
		_ = os.Remove(out)
		return os.WriteFile(out, b, spec.modeFor(rel))
	})
}

// ensureGomobile builds gomobile and gobind into <app>/.grmob/bin from the
// app's module graph and returns a PATH entry putting them first.
//
// Built rather than required on PATH for two reasons. The version: grmob's
// go.mod pins golang.org/x/mobile (its `tool` block), and binding with a
// different gomobile than the one grmob's bridge is tested with is an
// avoidable variable. And the dependency: gomobile bind compiles a generated
// program that imports golang.org/x/mobile/bind, which must be resolvable
// from the app's module — `go get` of the three packages below is what adds it,
// the step gomobile's own error message would otherwise ask for.
//
// gobind has to be on PATH, not merely built: gomobile finds it by name.
//
// Both steps are skipped when they would change nothing (see
// ensureGomobileTools): together they were a few seconds of every build.
//
// # Why `go get -tool`
//
// A plain `go get` of the three packages added golang.org/x/mobile to the
// app's go.mod as `// indirect` — and since no Go file in the app imports it,
// the app's next `go mod tidy` removed it again, and the next native build put
// it back. The two commands disagreed about the app's go.mod on every round.
// A `tool` directive is a requirement tidy keeps, so both are recorded that way
// — the same arrangement grmob's own go.mod uses, for the same reason. The bind
// package needs no directive of its own: it is in the module the tools already
// hold.
func ensureGomobile(root string) (string, error) {
	fmt.Println("Preparing gomobile (built from this module's graph)…")
	version, err := output(root, "go", "list", "-m", "-f", "{{.Version}}", "golang.org/x/mobile")
	if err != nil || version == "" {
		version = "latest"
	}
	tools := []string{"golang.org/x/mobile/cmd/gomobile", "golang.org/x/mobile/cmd/gobind"}
	if err := ensureGomobileTools(root, version, tools); err != nil {
		return "", err
	}
	bin := filepath.Join(root, ".grmob", "bin")
	return "PATH=" + bin + string(filepath.ListSeparator) + os.Getenv("PATH"), nil
}
