package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The bind step, and when it can be skipped (plan C4, N-141).
//
// gomobile bind is most of a warm native loop: on an M3 the Android build of a
// scaffolded app took 9 s, of which Gradle was 1 s, and the iOS build 39 s.
// Two things shrink it. -fast binds one ABI instead of four (Android) or one
// simulator slice instead of device + two simulator slices (iOS). And a bind
// whose inputs have not changed since the last one is skipped outright, which
// is the common case when the edit was to the shell, the manifest, or nothing.
//
// # The key
//
// "Inputs" are everything the bind reads that could change its output,
// written to a key file beside the output (grmob.aar.inputs,
// GrMob.xcframework.inputs) after a bind succeeds:
//
//	grmob bind inputs v1
//	args   the gomobile arguments: targets, -androidapi, -ldflags, packages
//	go     GOVERSION, GOFLAGS, GOEXPERIMENT, and the CGO_* flags
//	tools  golang.org/x/mobile's version (gomobile, gobind, the bind runtime)
//	extra  the NDK or Xcode the platform build uses
//	pkg    one line per non-standard package in the bound packages' graph:
//	         a module version for a package in the module cache, which is
//	         immutable, or a hash of its files for one that is not (the app's
//	         own packages, a replace directory such as a grmob checkout)
//
// The next run computes the same text and skips the bind when it matches and
// the output exists. Any error computing it means bind: a skip is only ever
// taken on positive evidence. -rebind forces a bind.
//
// # Why not Go's own build IDs
//
// The plan named "the Go build ID". `go list -export` reports one per
// package, but only by compiling the package, and for GOOS=android that means
// cgo with the NDK's compiler configured the way gomobile configures it —
// half a bind to decide whether to bind. The graph listing (`go list -deps`
// with GOOS and the platform's tags, which compiles nothing) plus file hashes
// gives the same answer for the packages an app can edit, and module versions
// cover the rest.
//
// For a local package the hash is of every non-test file in its directory and
// of its embedded files, not only the files this GOOS compiles: a change to a
// file the bind does not compile costs one unnecessary bind, while a missed
// file would cost a stale app, which is the failure that matters.

// bindSpec is one gomobile bind.
type bindSpec struct {
	goos     string   // the GOOS gomobile compiles for: "android" or "ios"
	tags     []string // the build tags gomobile adds for that GOOS
	args     []string // gomobile's full argument list
	packages []string // the bound packages, the tail of args
	out      string   // what bind writes: the .aar, or the .xcframework directory
	extra    []string // other inputs the output depends on (NDK, Xcode)
}

// bindKeySuffix names the key file written beside a bind's output.
const bindKeySuffix = ".inputs"

// runBind runs gomobile bind unless the last bind had the same inputs and its
// output is still there. env is the environment gomobile runs with, PATH
// entry included.
func runBind(root string, env []string, b bindSpec, force bool) error {
	keyFile := b.out + bindKeySuffix
	key, keyErr := bindKey(root, env, b)
	if keyErr != nil {
		fmt.Printf("  (binding: could not list the bind's inputs to compare them: %v)\n", keyErr)
	}
	if !force && keyErr == nil && fileExists(b.out) {
		if prev, err := os.ReadFile(keyFile); err == nil && string(prev) == key {
			fmt.Printf("  bind skipped: the Go sources, module versions and bind flags are unchanged since %s was made (-rebind forces one)\n",
				filepath.Base(b.out))
			return nil
		}
	}
	// Removed before binding, so an interrupted bind that left a partial
	// output behind is never mistaken for a finished one.
	_ = os.Remove(keyFile)
	if err := run(root, env, "gomobile", b.args...); err != nil {
		return err
	}
	if keyErr != nil {
		return nil
	}
	return os.WriteFile(keyFile, []byte(key), 0o644)
}

// bindKey computes the key described above.
func bindKey(root string, env []string, b bindSpec) (string, error) {
	var k strings.Builder
	k.WriteString("grmob bind inputs v1\n")
	fmt.Fprintf(&k, "args %q\n", b.args)
	for _, e := range b.extra {
		fmt.Fprintf(&k, "extra %s\n", e)
	}

	goenv, err := outputEnv(root, env, "go", "env", "GOVERSION", "GOFLAGS", "GOEXPERIMENT")
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&k, "go %q\n", strings.Split(goenv, "\n"))
	for _, v := range []string{"CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS"} {
		fmt.Fprintf(&k, "env %s=%q\n", v, os.Getenv(v))
	}
	mobile, err := mobileVersion(root, env)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&k, "tools golang.org/x/mobile %s\n", mobile)

	// The package graph as gomobile will compile it. GOARCH is fixed: the
	// graph rarely differs by architecture, and local packages are hashed
	// whole (every GOOS/GOARCH variant of their files) anyway.
	listEnv := append(append([]string{}, env...), "GOOS="+b.goos, "GOARCH=arm64", "CGO_ENABLED=1")
	args := []string{"list", "-deps", "-json=ImportPath,Dir,Standard,Module,EmbedFiles"}
	if len(b.tags) > 0 {
		args = append(args, "-tags", strings.Join(b.tags, ","))
	}
	args = append(args, b.packages...)
	listing, err := outputEnv(root, listEnv, "go", args...)
	if err != nil {
		return "", err
	}
	type module struct {
		Path, Version string
		Replace       *module
	}
	dec := json.NewDecoder(strings.NewReader(listing))
	var lines []string
	for {
		var pkg struct {
			ImportPath, Dir string
			Standard        bool
			Module          *module
			EmbedFiles      []string
		}
		if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return "", err
		}
		if pkg.Standard {
			continue // GOVERSION covers the standard library
		}
		m := pkg.Module
		switch {
		case m != nil && m.Replace == nil && m.Version != "":
			lines = append(lines, fmt.Sprintf("pkg %s %s@%s", pkg.ImportPath, m.Path, m.Version))
		case m != nil && m.Replace != nil && m.Replace.Version != "":
			lines = append(lines, fmt.Sprintf("pkg %s %s@%s => %s@%s", pkg.ImportPath, m.Path, m.Version, m.Replace.Path, m.Replace.Version))
		default:
			// The main module, or a directory replacement: files can change
			// under the same version, so their content is the key.
			sum, err := hashPackageDir(pkg.Dir, pkg.EmbedFiles)
			if err != nil {
				return "", err
			}
			lines = append(lines, fmt.Sprintf("pkg %s %s", pkg.ImportPath, sum))
		}
	}
	sort.Strings(lines)
	for _, l := range lines {
		k.WriteString(l)
		k.WriteByte('\n')
	}
	return k.String(), nil
}

// hashPackageDir hashes a package directory's files — every regular file
// directly in it except tests and the dot- and underscore-files the go
// command ignores — and its embedded files, which may sit in subdirectories.
func hashPackageDir(dir string, embeds []string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if !e.Type().IsRegular() || strings.HasSuffix(n, "_test.go") || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") {
			continue
		}
		names = append(names, n)
	}
	names = append(names, embeds...)
	h := sha256.New()
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(b)
		fmt.Fprintf(h, "%s\x00%x\n", n, sum)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// toolsKeyFile records which gomobile and gobind are in .grmob/bin.
const toolsKeyFile = "tools.inputs"

// ensureGomobileTools is ensureGomobile's two slow steps, each skipped when
// it would change nothing (plan C4: it used to run both on every build):
//
//	go get -tool gomobile gobind   skipped when go.mod already has both tool lines
//	go build -o .grmob/bin/        skipped when the binaries are there and were
//	                               built from the same x/mobile with the same Go
//
// A replace of golang.org/x/mobile by a directory is never skipped: its
// version does not change when its files do.
func ensureGomobileTools(root, version string, tools []string) error {
	have, err := goModTools(root)
	if err != nil || !have[tools[0]] || !have[tools[1]] {
		get := []string{"get", "-tool"}
		for _, p := range tools {
			get = append(get, p+"@"+version)
		}
		if err := run(root, nil, "go", get...); err != nil {
			return err
		}
	}

	bin := filepath.Join(root, ".grmob", "bin")
	key, keyErr := toolsKey(root)
	built := fileExists(filepath.Join(bin, "gomobile")) && fileExists(filepath.Join(bin, "gobind"))
	if keyErr == nil && built {
		if prev, err := os.ReadFile(filepath.Join(bin, toolsKeyFile)); err == nil && bytes.Equal(prev, key) {
			return nil
		}
	}
	_ = os.Remove(filepath.Join(bin, toolsKeyFile))
	if err := run(root, nil, "go", "build", "-o", bin+string(filepath.Separator), tools[0], tools[1]); err != nil {
		return err
	}
	if keyErr != nil {
		return nil
	}
	return os.WriteFile(filepath.Join(bin, toolsKeyFile), key, 0o644)
}

// toolsKey is the x/mobile version and the Go version the tools are built
// from, or an error when they cannot be cached (a directory replace).
func toolsKey(root string) ([]byte, error) {
	mobile, err := mobileVersion(root, nil)
	if err != nil {
		return nil, err
	}
	gover, err := output(root, "go", "env", "GOVERSION")
	if err != nil {
		return nil, err
	}
	return []byte(mobile + "\n" + gover + "\n"), nil
}

// mobileVersion names the golang.org/x/mobile the app resolves — the source
// of gomobile, gobind and the bind runtime — as "v0.0.0-…", or with its
// replacement. It is an error for a directory replacement, whose files change
// under one name, so neither key built on it is ever trusted to skip work.
func mobileVersion(root string, env []string) (string, error) {
	v, err := outputEnv(root, env, "go", "list", "-m", "-f",
		`{{.Version}}{{with .Replace}} => {{.Path}} {{or .Version "(directory)"}}{{end}}`, "golang.org/x/mobile")
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(v, "(directory)") {
		return "", errors.New("golang.org/x/mobile is replaced by a directory")
	}
	return v, nil
}

// goModTools returns the tool directives in root's go.mod.
func goModTools(root string) (map[string]bool, error) {
	out, err := output(root, "go", "mod", "edit", "-json")
	if err != nil {
		return nil, err
	}
	var mod struct {
		Tool []struct{ Path string }
	}
	if err := json.Unmarshal([]byte(out), &mod); err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, t := range mod.Tool {
		have[t.Path] = true
	}
	return have, nil
}
