package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// The prerequisite checks, one table per target.
//
// doctor prints all three; `grmob android` and `grmob ios` run their own table
// first and stop with its remedies before starting anything slow. One set of
// checks serves both so that the advice doctor prints is exactly the condition
// the build will hold you to — two lists would disagree the first time one of
// them was edited.
//
// gomobile is not on either list. The native commands build gomobile and
// gobind from the app's own module graph (see ensureGomobile), so the version
// that binds the app is the one grmob's go.mod pins, and nothing needs to be
// installed globally.

// check is one prerequisite: what was looked for, whether it is there, what
// was found, and what to do when it is not.
type check struct {
	item   string
	ok     bool
	detail string // what was found, or why it failed
	fix    string // the remedy; printed only when !ok
	// optional checks are reported but do not block a build: adb is needed to
	// install an APK, not to make one.
	optional bool
}

func cmdDoctor(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("doctor takes no arguments")
	}
	browser := wasmChecks()
	// Run inside an app, doctor also checks the app's own module, not just
	// the machine: the dev server is compiled from it. Outside one there is
	// no module to check, and the row is left out rather than failed.
	root, err := findAppRoot()
	inApp := err == nil
	if inApp {
		browser = append(browser, devServerCheck(root))
	}
	report("Browser (WASM)", browser)

	// The device and simulator rows are doctor's alone. The builds settle
	// the device themselves when -install or -run asks for one, and asking
	// adb on every build would start its server for nothing.
	android, env := androidProbe(root)
	if env.sdk != "" {
		android = append(android, androidDeviceCheck(env.sdk))
	}
	report("Android", android)
	ios := iosChecks()
	if blocking(ios) == nil {
		ios = append(ios, simulatorCheck())
	}
	report("iOS", ios)

	if inApp {
		cfg, err := readConfig(root)
		if err != nil {
			fmt.Printf("\nThis app — %v\n", err)
			return nil
		}
		checks := appChecks(root, cfg)
		notes := 0
		for _, c := range checks {
			if !c.ok {
				notes++
			}
		}
		state := "nothing to do"
		if notes > 0 {
			state = fmt.Sprintf("%d to look at", notes)
		}
		fmt.Printf("\nThis app (%s) — %s\n", cfg.Name, state)
		printRows(checks)
	}
	return nil
}

// report prints one target's table and whether the target is buildable.
func report(target string, checks []check) {
	ready := blocking(checks) == nil
	state := "ready"
	if !ready {
		state = "not ready"
	}
	fmt.Printf("\n%s — %s\n", target, state)
	printRows(checks)
}

// printRows prints a table's rows: a mark, the item, what was found, and the
// remedy under a row that failed.
func printRows(checks []check) {
	for _, c := range checks {
		mark := "✓"
		if !c.ok {
			mark = "✗"
			if c.optional {
				mark = "-"
			}
		}
		fmt.Printf("  %s %-22s %s\n", mark, c.item, c.detail)
		if !c.ok && c.fix != "" {
			for _, line := range strings.Split(c.fix, "\n") {
				fmt.Printf("      %s\n", line)
			}
		}
	}
}

// blocking returns an error naming every failed required check with its
// remedy, or nil when the target can build.
func blocking(checks []check) error {
	var msgs []string
	for _, c := range checks {
		if !c.ok && !c.optional {
			msgs = append(msgs, fmt.Sprintf("%s: %s\n    %s", c.item, c.detail, strings.ReplaceAll(c.fix, "\n", "\n    ")))
		}
	}
	if len(msgs) == 0 {
		return nil
	}
	return errors.New(strings.Join(msgs, "\n"))
}

// --- Browser ---------------------------------------------------------------

func wasmChecks() []check {
	var out []check

	goVer, err := output("", "go", "env", "GOVERSION")
	c := check{item: "Go 1.26+", detail: goVer,
		fix: "Install Go 1.26 or newer: https://go.dev/dl/"}
	if err != nil {
		c.detail = "go not found on PATH"
	} else {
		c.ok = goAtLeast(goVer, 1, 26)
	}
	out = append(out, c)

	// wasm_exec.js is the JS half of Go's js/wasm port. build.sh copies it
	// from the toolchain so the shim always matches the compiler that made
	// main.wasm; a toolchain packaged without it (some distro packages split
	// it out) cannot run a module at all.
	c = check{item: "wasm_exec.js", fix: "Reinstall Go from https://go.dev/dl/ (this toolchain ships without its js/wasm support files)"}
	if goroot, err := output("", "go", "env", "GOROOT"); err == nil {
		for _, p := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
			if fileExists(filepath.Join(goroot, p)) {
				c.ok, c.detail = true, filepath.Join(goroot, p)
				break
			}
		}
		if !c.ok {
			c.detail = "not in " + goroot
		}
	}
	return append(out, c)
}

// devServerCheck asks whether the app's dev.sh can compile the dev server,
// github.com/rohanthewiz/grmob/serve, from the app's module. It can fail
// where the build does not: serve imports RWeb, the app's own code does not,
// so an app whose go.mod does not name serve as a tool has had RWeb's go.sum
// lines removed by `go mod tidy`. Every app made before `grmob new` wrote that
// tool line is one, the first time it upgrades to a grmob whose serve uses
// RWeb.
//
// The probe is `go list -deps` on the package, which loads every import and
// so fails exactly as `go run` would, on a missing go.sum line or anything
// else. Plain `go list` of the package is not enough: it resolves the
// package without its imports and passes with the sums missing. Checking the
// tool line in go.mod would not be enough either: a tool line added without
// a tidy after it still fails.
//
// Optional because it does not block a build: ./build.sh and `grmob web` do
// not compile serve. Only ./dev.sh does.
func devServerCheck(root string) check {
	c := check{item: "dev server (dev.sh)", optional: true,
		fix: "In " + root + ", run:\n" +
			"  go mod edit -tool=" + grmobModule + "/serve && go mod tidy"}
	if _, err := output(root, "go", "list", "-deps", grmobModule+"/serve"); err != nil {
		// The first line of go's stderr is the reason ("missing go.sum entry
		// for module providing package github.com/rohanthewiz/rweb ..."); the
		// rest is go's own remedy, which with a replace directive names a
		// pseudo-version that does not exist, so the fix above replaces it.
		msg := err.Error()
		if i := strings.Index(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		if i := strings.Index(msg, "; to add:"); i >= 0 {
			msg = msg[:i]
		}
		// go prefixes the reason with the importing file's position
		// (".../serve/dev.go:18:2: "), which is grmob's source, not the
		// app's, and only lengthens the row.
		c.detail = goPosPrefix.ReplaceAllString(firstLine(msg), "")
		return c
	}
	c.ok, c.detail = true, "compiles from this app's module"
	return c
}

var goPosPrefix = regexp.MustCompile(`^\S+\.go:\d+:\d+: `)

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// goAtLeast compares a GOVERSION string ("go1.26.1", "go1.27rc1") against a
// minimum major.minor.
func goAtLeast(v string, major, minor int) bool {
	m := regexp.MustCompile(`^go(\d+)\.(\d+)`).FindStringSubmatch(v)
	if m == nil {
		return false
	}
	maj, _ := strconv.Atoi(m[1])
	mnr, _ := strconv.Atoi(m[2])
	return maj > major || (maj == major && mnr >= minor)
}

// --- Android ---------------------------------------------------------------

// androidEnv is where the Android toolchain was found. Filled by
// androidProbe and handed to the build so it runs against the same SDK,
// NDK and JDK that were checked.
type androidEnv struct {
	sdk, ndk, javaHome string
}

// env is the environment gomobile and Gradle need. gomobile reads
// ANDROID_HOME, and ANDROID_NDK_HOME only when the user set one; Gradle reads
// ANDROID_HOME (in place of a local.properties) and JAVA_HOME.
func (e androidEnv) env() []string {
	env := []string{"ANDROID_HOME=" + e.sdk}
	if e.ndk != "" {
		env = append(env, "ANDROID_NDK_HOME="+e.ndk)
	}
	if e.javaHome != "" {
		env = append(env, "JAVA_HOME="+e.javaHome)
	}
	return env
}

// androidProbe checks the Android toolchain. root is the app's root, or ""
// outside an app; it decides which compileSdk the platform row asks for.
func androidProbe(root string) ([]check, androidEnv) {
	var env androidEnv
	var out []check

	sdkFix := "Install Android Studio (https://developer.android.com/studio) and open it once,\n" +
		"or install the command-line tools and set ANDROID_HOME to the SDK directory."
	c := check{item: "Android SDK", fix: sdkFix}
	env.sdk = androidSDKDir()
	switch {
	case env.sdk == "":
		c.detail = "ANDROID_HOME is not set and no SDK is at the default location"
	case !fileExists(filepath.Join(env.sdk, "platforms")):
		c.detail = env.sdk + " has no platforms/ — the SDK is incomplete"
	default:
		c.ok, c.detail = true, env.sdk
	}
	out = append(out, c)
	if c.ok {
		out = append(out, platformChecks(env.sdk, compileSdk(root))...)
	}

	// gomobile compiles Go's runtime for Android with the NDK's clang.
	//
	// Which NDK is left to gomobile unless ANDROID_NDK_HOME says otherwise:
	// given only ANDROID_HOME it takes the newest side-by-side NDK under
	// $ANDROID_HOME/ndk that supports the requested targets, reading each
	// one's meta/platforms.json and meta/abis.json. That is a better answer
	// than a newest-by-name pick here (a newest NDK can have dropped an ABI
	// the shell still builds), so this check asks only whether there is
	// anything for gomobile to choose from.
	c = check{item: "Android NDK", fix: "Android Studio → Settings → Languages & Frameworks → Android SDK → SDK Tools →\n" +
		"check \"NDK (Side by side)\" and apply. Or: sdkmanager --install \"ndk;28.2.13676358\""}
	if ndk := os.Getenv("ANDROID_NDK_HOME"); ndk != "" {
		env.ndk = ndk
		c.ok, c.detail = fileExists(ndk), ndk
		if !c.ok {
			c.detail = "ANDROID_NDK_HOME is " + ndk + ", which does not exist"
		}
	} else if names := subdirs(filepath.Join(env.sdk, "ndk")); env.sdk != "" && len(names) > 0 {
		c.ok, c.detail = true, strings.Join(names, ", ")+" in "+filepath.Join(env.sdk, "ndk")
	} else {
		c.detail = "no NDK installed"
	}
	out = append(out, c)

	// The shell's Gradle plugin (AGP 9) runs on JDK 17 or newer. macOS ships
	// a /usr/bin/java stub that exists and fails, so presence on PATH says
	// nothing; the version is what is checked. Android Studio's bundled JBR
	// is accepted too, which is the JDK most people who installed Studio
	// already have without knowing it.
	c = check{item: "JDK 17+", fix: "Install a JDK 17 or newer (e.g. `brew install openjdk@21`), or install Android Studio,\n" +
		"whose bundled JBR is used automatically."}
	if home, ver := findJDK(17); home != "" || ver > 0 {
		env.javaHome = home
		c.ok = ver >= 17
		c.detail = fmt.Sprintf("Java %d", ver)
		if home != "" {
			c.detail += " at " + home
		}
		if !c.ok {
			c.detail += " (too old)"
		}
	} else {
		c.detail = "no working java found"
	}
	out = append(out, c)

	c = check{item: "adb", optional: true, detail: "not found (needed only for -install)",
		fix: "Install \"Android SDK Platform-Tools\" from the SDK Manager."}
	if env.sdk != "" && fileExists(filepath.Join(env.sdk, "platform-tools", "adb")) {
		c.ok, c.detail = true, filepath.Join(env.sdk, "platform-tools", "adb")
	}
	out = append(out, c)

	return out, env
}

// androidSDKDir finds the SDK: ANDROID_HOME, then its older name
// ANDROID_SDK_ROOT, then the location Android Studio installs to.
func androidSDKDir() string {
	for _, v := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if d := os.Getenv(v); d != "" {
			return d
		}
	}
	home, _ := os.UserHomeDir()
	var d string
	switch runtime.GOOS {
	case "darwin":
		d = filepath.Join(home, "Library", "Android", "sdk")
	case "windows":
		d = filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk")
	default:
		d = filepath.Join(home, "Android", "Sdk")
	}
	if fileExists(d) {
		return d
	}
	return ""
}

// findJDK returns a JAVA_HOME to hand Gradle (empty when the java on PATH
// should be used as is) and the Java feature version found. Candidates are
// tried in the order Gradle itself would honour them, and the first that is
// new enough wins; if none is, the newest seen is reported so doctor can say
// "too old" rather than "missing".
func findJDK(min int) (home string, version int) {
	type cand struct{ home, java string }
	var cands []cand
	if h := os.Getenv("JAVA_HOME"); h != "" {
		cands = append(cands, cand{h, filepath.Join(h, "bin", "java")})
	}
	cands = append(cands, cand{"", "java"})
	if runtime.GOOS == "darwin" {
		if h, err := output("", "/usr/libexec/java_home", "-v", strconv.Itoa(min)+"+"); err == nil && h != "" {
			cands = append(cands, cand{h, filepath.Join(h, "bin", "java")})
		}
		for _, h := range []string{
			"/Applications/Android Studio.app/Contents/jbr/Contents/Home",
			"/Applications/Android Studio Preview.app/Contents/jbr/Contents/Home",
		} {
			cands = append(cands, cand{h, filepath.Join(h, "bin", "java")})
		}
	}
	bestHome, best := "", 0
	for _, c := range cands {
		v := javaVersion(c.java)
		if v >= min {
			return c.home, v
		}
		if v > best {
			bestHome, best = c.home, v
		}
	}
	return bestHome, best
}

// javaVersion runs `java -version` and returns the feature version: 17 for
// "17.0.9", 8 for the old "1.8.0_392" scheme, 0 when it does not run.
func javaVersion(java string) int {
	cmd := exec.Command(java, "-version")
	b, err := cmd.CombinedOutput() // the version banner goes to stderr
	if err != nil {
		return 0
	}
	m := regexp.MustCompile(`version "(\d+)(?:\.(\d+))?`).FindSubmatch(b)
	if m == nil {
		return 0
	}
	v, _ := strconv.Atoi(string(m[1]))
	if v == 1 && len(m[2]) > 0 {
		v, _ = strconv.Atoi(string(m[2]))
	}
	return v
}

// --- iOS -------------------------------------------------------------------

func iosChecks() []check {
	if runtime.GOOS != "darwin" {
		return []check{{item: "macOS", detail: "iOS apps can only be built on macOS",
			fix: "Build the iOS target on a Mac."}}
	}
	var out []check

	// gomobile drives xcodebuild to assemble the xcframework, and the
	// Command Line Tools alone do not have it — the most common state of a
	// Mac that has only ever built Go. `xcodebuild -version` is the test
	// because it fails in exactly that state.
	c := check{item: "Xcode", fix: "Install Xcode from the App Store, then:\n" +
		"  sudo xcode-select -s /Applications/Xcode.app\n" +
		"  sudo xcodebuild -license accept\n" +
		"  xcodebuild -runFirstLaunch"}
	if v, err := output("", "xcodebuild", "-version"); err == nil {
		c.ok = true
		c.detail, _, _ = strings.Cut(v, "\n")
	} else {
		c.detail = "xcodebuild is not usable (Command Line Tools only, or the license is not accepted)"
	}
	out = append(out, c)

	// Recent Xcode releases download platform SDKs separately. Without the
	// simulator SDK the bind's iossimulator slice and the simulator build
	// both fail with a message about a missing destination.
	c = check{item: "iOS Simulator SDK", fix: "xcodebuild -downloadPlatform iOS"}
	if sdks, err := output("", "xcodebuild", "-showsdks"); err == nil && strings.Contains(sdks, "iphonesimulator") {
		c.ok, c.detail = true, "installed"
	} else {
		c.detail = "not installed"
	}
	out = append(out, c)

	// The Xcode project is generated from project.yml rather than tracked,
	// the way this repository's own ios/ is.
	c = check{item: "xcodegen", fix: "brew install xcodegen"}
	if p, err := exec.LookPath("xcodegen"); err == nil {
		c.ok, c.detail = true, p
	} else {
		c.detail = "not found on PATH"
	}
	return append(out, c)
}

// --- Android platform, licences, device (plan C3, N-141) -------------------

// defaultCompileSdk is the Android shell's compileSdk at this command's
// release, for doctor run outside an app, where there is no shell or go.mod
// to read it from. TestDefaultCompileSdkMatchesTheShell holds it to
// android/app/build.gradle.
const defaultCompileSdk = 35

var compileSdkLine = regexp.MustCompile(`(?m)^\s*compileSdk\s*=?\s*(\d+)\s*$`)

// compileSdk is the Android platform the app's shell compiles against: read
// from the app's own android/app/build.gradle when it has a shell (the app may
// have raised it), else from the shell go.mod's grmob would copy, else the
// constant. root is "" outside an app.
func compileSdk(root string) int {
	var candidates []string
	if root != "" {
		candidates = append(candidates, filepath.Join(root, "android", "app", "build.gradle"))
		if dir, err := grmobDir(root); err == nil {
			candidates = append(candidates, filepath.Join(dir, "android", "app", "build.gradle"))
		}
	}
	for _, p := range candidates {
		if b, err := os.ReadFile(p); err == nil {
			if m := compileSdkLine.FindSubmatch(b); m != nil {
				if n, err := strconv.Atoi(string(m[1])); err == nil {
					return n
				}
			}
		}
	}
	return defaultCompileSdk
}

// platformChecks are the compileSdk platform and the SDK licences.
//
// They go together because the Android Gradle plugin installs a missing
// platform by itself, but only when the licences are accepted. So a missing
// platform is a note when the licences are there (the first build downloads
// it) and a blocker when they are not: that build stops with "Failed to
// install the following Android SDK packages as some licences have not been
// accepted", after the bind. The licences row on its own is a note, because an
// SDK that already has everything the build needs never asks for them.
func platformChecks(sdk string, level int) []check {
	sdkmanager := filepath.Join(sdk, "cmdline-tools", "latest", "bin", "sdkmanager")
	licensed := fileExists(filepath.Join(sdk, "licenses", "android-sdk-license"))
	platform := fmt.Sprintf("platforms/android-%d", level)

	p := check{item: fmt.Sprintf("Android %d platform", level),
		fix: fmt.Sprintf("Android Studio → Settings → Languages & Frameworks → Android SDK → SDK Platforms → Android %d,\n"+
			"or: %s \"platforms;android-%d\"", level, sdkmanager, level)}
	switch {
	case fileExists(filepath.Join(sdk, filepath.FromSlash(platform))):
		p.ok, p.detail = true, platform+" (the shell's compileSdk)"
	case licensed:
		p.optional = true
		p.detail = "not installed; the first Gradle build downloads it"
	default:
		p.detail = "not installed, and Gradle cannot download it until the SDK licences are accepted"
		p.fix = "yes | " + sdkmanager + " --licenses\n" + p.fix
	}

	l := check{item: "SDK licences", optional: true,
		fix: "yes | " + sdkmanager + " --licenses\n(Android Studio accepts them when its SDK Manager installs a package)"}
	if licensed {
		l.ok, l.detail = true, "accepted"
	} else {
		l.detail = "not accepted: Gradle cannot download SDK packages a build is missing"
	}
	return []check{p, l}
}

// androidDeviceCheck lists the devices adb sees. A note, not a blocker: a
// device is needed to install, not to build.
func androidDeviceCheck(sdk string) check {
	c := check{item: "device", optional: true,
		fix: "Start an emulator (Android Studio → Device Manager) or connect a phone with USB debugging on."}
	adb := filepath.Join(sdk, "platform-tools", "adb")
	if !fileExists(adb) {
		c.detail = "no adb to ask (needed only for -install)"
		return c
	}
	out, err := output("", adb, "devices", "-l")
	if err != nil {
		c.detail = "adb devices failed: " + firstLine(err.Error())
		return c
	}
	devs := parseADBDevices(out)
	var ready, other []string
	for _, d := range devs {
		if d.state == "device" {
			ready = append(ready, d.describe())
		} else {
			other = append(other, d.describe())
		}
	}
	switch {
	case len(ready) > 0:
		c.ok, c.detail = true, strings.Join(ready, ", ")
		if len(ready) > 1 {
			c.detail += " (-install needs -s <serial> to choose)"
		}
	case len(other) > 0:
		c.detail = "none ready: " + strings.Join(other, ", ")
		c.fix = ""
	default:
		c.detail = "none connected (needed only for -install)"
	}
	return c
}

// simulatorCheck is the iOS counterpart: is a simulator booted for -run.
func simulatorCheck() check {
	c := check{item: "booted simulator", optional: true, fix: "open -a Simulator"}
	n, err := bootedSimulators()
	switch {
	case err != nil:
		c.detail = "could not ask simctl: " + firstLine(err.Error())
	case n == 0:
		c.detail = "none booted (needed only for -run)"
	default:
		c.ok, c.detail = true, fmt.Sprintf("%d booted", n)
	}
	return c
}

// --- This app (plan C3, N-141) ---------------------------------------------

// appChecks are the rows about the app rather than the machine: whether its
// go.mod runs this command as a tool, whether a go.work is changing which
// modules it builds with, and whether the files grmob copied into it once
// (the host page, the native shells) have fallen behind go.mod's grmob.
// All are notes: each has a reason to be the way it is.
func appChecks(root string, cfg appConfig) []check {
	var out []check

	c := check{item: "go tool grmob", optional: true,
		fix: "go get -tool " + grmobModule + "/cmd/grmob"}
	if tools, err := goModTools(root); err != nil {
		c.detail = firstLine(err.Error())
	} else if tools[grmobModule+"/cmd/grmob"] {
		c.ok, c.detail = true, "registered in go.mod"
	} else {
		c.detail = "not registered in go.mod (an app made before `grmob new` did it)"
	}
	out = append(out, c)

	// A go.work above the app makes every go command in it build against the
	// workspace's modules, so the grmob compiled in — and the runtime, shells
	// and host page copied from it — may not be the version go.mod names.
	// Deliberate when developing grmob alongside the app, a surprise
	// otherwise; either way it changes what every other row means.
	c = check{item: "go.work", optional: true,
		fix: "Run a command with GOWORK=off to build as go.mod alone says,\nor remove the go.work if it is left over."}
	gowork, err := output(root, "go", "env", "GOWORK")
	switch {
	case err != nil:
		c.detail = firstLine(err.Error())
	case gowork == "" || gowork == "off":
		c.ok, c.detail = true, "none: builds use go.mod alone"
	default:
		c.detail = gowork + " is in effect"
		if dir, err := grmobDir(root); err == nil {
			c.detail += "; grmob comes from " + dir
		}
	}
	out = append(out, c)

	c = check{item: "host page", optional: true}
	state, version, err := hostPageStatus(root, cfg)
	switch {
	case err != nil:
		c.detail = firstLine(err.Error())
	case state == hostPageCurrent:
		c.ok, c.detail = true, hostPagePath+" is grmob "+version+"'s page"
	case state == hostPageWritten:
		c.detail, c.fix = hostPagePath+" is missing", "go tool grmob web   # renders it"
	default:
		c.detail = hostPagePath + " differs from grmob " + version + "'s page (an older page, or your edits)"
		c.fix = "go tool grmob web -refresh   # re-renders it; overwrites edits, so commit first"
	}
	out = append(out, c)

	out = append(out, shellCheck(root, androidShell, androidPatches(cfg)))
	return append(out, shellCheck(root, iosShell, iosPatches(cfg)))
}

// shellCheck reports a vendored shell against the one go.mod's grmob makes for
// this app, without writing anything: vendorShell's comparison, as a row.
func shellCheck(root string, spec shellSpec, patches []patch) check {
	c := check{item: spec.dir + "/ shell", optional: true}
	dst := filepath.Join(root, spec.dir)
	if !fileExists(dst) {
		c.ok, c.detail = true, "not copied yet (`go tool grmob "+spec.dir+"` copies it)"
		return c
	}
	stamp, recorded, err := readStamp(dst)
	if err != nil {
		c.detail = firstLine(err.Error())
		return c
	}
	if !recorded {
		c.ok, c.detail = true, "no "+shellRecord+": made or adopted by hand, so not compared"
		return c
	}
	src, err := grmobDir(root)
	if err != nil {
		c.detail = firstLine(err.Error())
		return c
	}
	version, err := grmobVersion(root)
	if err != nil {
		c.detail = firstLine(err.Error())
		return c
	}
	files, err := renderShell(filepath.Join(src, spec.dir), spec, patches, false)
	if err != nil {
		c.detail = firstLine(err.Error())
		return c
	}
	runtimeChanges, _ := syncRuntime(dst, files, spec, true)

	switch {
	case stamp.hash == appOwnedHash(files, spec):
		c.ok, c.detail = true, "current with grmob "+version
	case stamp.hash == "" && stamp.version == version:
		// An old record at go.mod's version: the next build completes it
		// (migrateStamp) without anything to bring in.
		c.ok, c.detail = true, "copied from grmob "+version
	default:
		changed, _, err := shellDrift(dst, files, spec)
		if err != nil {
			c.detail = firstLine(err.Error())
			return c
		}
		if len(changed) == 0 {
			c.ok, c.detail = true, "current with grmob "+version+" (the next build updates the record)"
			break
		}
		c.detail = fmt.Sprintf("copied from grmob %s; %d file(s) differ from grmob %s's shell", stamp.version, len(changed), version)
		c.fix = "go tool grmob upgrade -diff " + spec.dir + "   # what changed\n" +
			"go tool grmob upgrade " + spec.dir + "         # bring it in, keeping your edits"
	}
	if len(runtimeChanges) > 0 {
		c.detail += fmt.Sprintf("; the next build syncs %d runtime file(s)", len(runtimeChanges))
	}
	return c
}

// --- helpers ---------------------------------------------------------------

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// subdirs lists the names of dir's subdirectories, or nil when it has none or
// does not exist. Deliberately unordered by version: see the NDK check for why
// choosing among them is gomobile's job, not this command's.
func subdirs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}
