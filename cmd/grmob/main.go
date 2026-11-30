// Command grmob starts and builds GrMob apps that live in their own module.
//
//	grmob new <dir>          scaffold an app: Go app package, browser host, build script
//	grmob dev [serve flags]  the browser edit loop: grmob's dev server, from the app's module
//	grmob doctor             which targets this machine can build, what is missing, and
//	                         (inside an app) which of grmob's copies have fallen behind
//	grmob android [-install] bind the app into the Android shell and assemble an APK
//	grmob ios [-open] [-run] bind the app into the iOS shell and build it for the simulator
//	grmob web [-refresh]     check the host page against go.mod's grmob, then build for the browser
//	grmob upgrade [-diff]    bring the native shells up to go.mod's grmob, keeping the app's edits
//	grmob version            the grmob version this command was built from
//
// Start an app with the latest release:
//
//	go run github.com/rohanthewiz/grmob/cmd/grmob@latest new myapp
//
// The scaffold registers the command as a tool in the app's go.mod, so from
// then on it is `go tool grmob android`, at the same version as the framework
// the app uses.
//
// # Why a command and not a copy of this repository's scripts
//
// Everything in this repository that builds an app assumes it runs from the
// grmob module root: ./build.sh builds ./wasm, whose main.go dot-imports an
// example; android/build.sh and ios/build.sh bind ./examples/mobileapp; the
// shells sit beside them. An app in its own module could only copy those
// files, and a copy is pinned to whatever version it was read from. The
// failures that follow are quiet — a grmob-runtime.js from an older release
// that erases every core.Gap, a hand-patched runtime that the next version
// bump overwrites, a host page with no Shutdown so the dev server can only
// page-reload.
//
// So the scaffold keeps the rule "anything grmob owns comes from the grmob
// module in go.mod, at build time":
//
//	app module (yours)                     grmob module (go.mod pins it)
//	──────────────────                     ─────────────────────────────
//	app/app.go         ─── imports ──────▶ core, mobile, ...
//	wasm/main.go       ─── webhost.Run ──▶ webhost
//	                                       wasm/grmob-runtime.js ┐
//	build.sh           ─── copies ◀──────── wasm/camera.js        ┘ each build, if changed
//	dev server         ─── go run ───────▶ serve -dev
//	android/…/runtime  ◀── synced ───────── android/…/runtime ┐ each native build
//	ios/GrMob/Runtime  ◀── synced ───────── ios/GrMob/Runtime  ┘ (shell.go)
//	android/, ios/     ◀── vendored once ── android/, ios/  (`grmob upgrade` merges later changes)
//	wasm/index.html    ◀── rendered once ── cmd/grmob/templates  (re-render with web -refresh)
//
// The things copied into the app and kept there are the native shells (all
// but their renderer sources) and the host page, because an app is expected
// to edit them (icons, permissions, its own name, its page frame). The
// shells keep a record of what was copied and a pristine copy of it, so a
// native build notes when go.mod's grmob has moved on and `grmob upgrade` can
// bring the changes in without overwriting the app's edits; `grmob web`
// compares the host page with a fresh render instead (see cmdWeb for why no
// record).
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// grmobModule is this framework's module path: the dependency the scaffold
// adds, and the module whose directory the native commands copy shells from.
const grmobModule = "github.com/rohanthewiz/grmob"

// configFile marks an app's root and records the two identities the native
// shells need and Go code does not: the name a launcher shows and the
// platform application ID. JSON rather than a Go file because it is read by
// this command, not compiled into the app.
const configFile = "grmob.json"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch cmd, args := os.Args[1], os.Args[2:]; cmd {
	case "new":
		err = cmdNew(args)
	case "doctor":
		err = cmdDoctor(args)
	case "android":
		err = cmdAndroid(args)
	case "ios":
		err = cmdIOS(args)
	case "web":
		err = cmdWeb(args)
	case "dev":
		err = cmdDev(args)
	case "upgrade":
		err = cmdUpgrade(args)
	case "version", "-version", "--version":
		fmt.Println(versionString())
	case "help", "-h", "-help", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "grmob: unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "grmob: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: grmob <command> [flags]

  new <dir>     scaffold a GrMob app targeting the browser (WASM)
  dev           the browser edit loop: dev server with hot reload (dev.sh's job)
  doctor        report which targets this machine can build, and inside an
                app, whether its copies of grmob's files have fallen behind
  android       build the app for Android (needs Android SDK + NDK, JDK 17+);
                -fast binds one ABI, -install -s <serial> picks the device
  ios           build the app for iOS (needs Xcode + xcodegen, macOS only);
                -fast binds this Mac's simulator slice only
  web           build the app for the browser; warns when wasm/index.html
                differs from go.mod's grmob page (-refresh re-renders it)
  upgrade       bring android/ and ios/ up to go.mod's grmob, keeping your
                edits (-diff shows the changes and writes nothing)
  version       print the grmob version this command was built from

Run "grmob <command> -h" for a command's flags.
`)
}

// run executes a command with its output streamed to the terminal, so a long
// gomobile or Gradle step shows progress instead of going silent for minutes.
// env entries are appended to the current environment.
func run(dir string, env []string, name string, args ...string) error {
	fmt.Printf("  $ %s %s\n", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), env...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// output executes a command and returns its trimmed stdout. On failure the
// error carries stderr, which is where go and xcodebuild put the explanation.
func output(dir string, name string, args ...string) (string, error) {
	return outputEnv(dir, nil, name, args...)
}

// outputEnv is output with env entries appended to the current environment,
// as run takes them: the bind key lists packages with gomobile's GOOS.
func outputEnv(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return "", fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// findAppRoot walks up from the working directory to the directory holding
// grmob.json, so the native commands work from anywhere inside an app the way
// go commands work from anywhere inside a module.
func findAppRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, configFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s in this directory or any parent; run this inside an app made by `grmob new`", configFile)
		}
		dir = parent
	}
}

// grmobDir is the directory of the grmob module the app at root resolves —
// the module cache for a normal require, the checkout for a replace. It is
// where the runtime JS and the native shells are read from, which is what
// keeps them at the same version as the Go code the app compiles against.
func grmobDir(root string) (string, error) {
	return output(root, "go", "list", "-m", "-f", "{{.Dir}}", grmobModule)
}

// grmobVersion identifies the resolved grmob module for the vendored-shell
// record: the version for a require, "replace <dir>" for a local checkout,
// where there is no version and the directory is the identity.
func grmobVersion(root string) (string, error) {
	return output(root, "go", "list", "-m", "-f", "{{if .Replace}}replace {{.Replace.Path}}{{else}}{{.Version}}{{end}}", grmobModule)
}
