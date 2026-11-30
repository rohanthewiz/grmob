package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// A vendored shell after its first copy (plan C5, N-141).
//
// The first native build copies grmob's android/ or ios/ into the app. Before
// this file, that copy was the end of grmob's involvement: a newer grmob only
// warned, and the one remedy, -refresh, overwrote everything the app had
// changed (its manifest, its versionCode and signing, its project.yml, its
// icons). And copyTree never deletes, so a runtime file grmob renamed was left
// behind beside its successor and failed to compile as a redeclaration.
//
// The shell is now split by owner, and each part follows go.mod's grmob in
// its own way:
//
//	android/                                   owner     follows go.mod's grmob by
//	├── app/src/main/java/com/grmob/runtime/   grmob     a sync on every native build:
//	│   (ios/GrMob/Runtime/)                             added, updated and deleted to
//	│                                                    match the module exactly
//	├── every other file grmob copied          the app   copied once; `grmob upgrade`
//	│                                                    brings grmob's later changes
//	│                                                    to the files the app left alone,
//	│                                                    and merges the ones it edited
//	├── .grmob-shell                           grmob     the record: the version copied
//	│                                                    and a hash of the app-owned files
//	└── .grmob-base/                           grmob     the app-owned files exactly as
//	                                                     copied: the merge base
//
// # Why the runtime directory is grmob's outright
//
// Those sources are the renderer: they apply the Go side's patch format, and
// a renderer one release behind the Go side draws layout that is subtly wrong
// rather than failing. Nothing in them is the app's to change, which is the
// rule build.sh already applies to grmob-runtime.js on the web. So they are
// mirrored, not merged: a file there that grmob does not have is deleted, and
// a local edit is overwritten (the sync names every file it touches).
//
// # Why a content hash and not the version
//
// A version says nothing under a replace directive, where the recorded
// "replace /path/to/grmob" stays the same while the checkout moves on, so a
// stale shell was never noticed by exactly the people changing the shells.
// The hash is of what grmob would copy for this app today, identity patches
// included, so it also notices a grmob.json edit (a new name, alarms turned
// on) that the shell has not taken yet.
//
// # Why the pristine copy lives inside the shell
//
// A three-way merge needs the base: what grmob copied, before the app edited
// it. Kept in android/.grmob-base/, it travels with the shell. It is
// committed with it (the scaffold's .gitignore ignores .grmob/ at the app
// root, which holds build tools), it is deleted with it when an app starts
// its shell over, and no build tool looks inside a dot-directory: Gradle reads
// only what settings.gradle includes, xcodegen only the sources project.yml
// names.

// shellBaseDir is the pristine copy's directory inside a vendored shell.
const shellBaseDir = ".grmob-base"

// skipped reports whether rel (slash-separated, relative to the shell dir) is
// excluded from the copy by spec.skip.
func (spec shellSpec) skipped(rel string) bool {
	for _, s := range spec.skip {
		if rel == s || strings.HasPrefix(rel, s+"/") {
			return true
		}
	}
	return false
}

// isRuntime reports whether rel is inside the framework-owned runtime
// directory, which is synced on every build rather than copied once.
func (spec shellSpec) isRuntime(rel string) bool {
	return spec.runtime != "" && (rel == spec.runtime || strings.HasPrefix(rel, spec.runtime+"/"))
}

// modeFor is the mode a shell file is written with. The module cache stores
// every file read-only and without an execute bit, so modes are restated from
// spec.executable rather than copied.
func (spec shellSpec) modeFor(rel string) fs.FileMode {
	if slices.Contains(spec.executable, rel) {
		return 0o755
	}
	return 0o644
}

// shellFile is one file of a shell, as rendered or as read from disk.
type shellFile struct {
	data []byte
	mode fs.FileMode
}

// shellFiles maps slash-separated paths, relative to the shell directory, to
// their files.
type shellFiles map[string]shellFile

// sortedPaths returns the paths in lexical order, so every walk over a shell
// (hashing, printing, writing) is deterministic.
func (files shellFiles) sortedPaths() []string {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

// appOwned returns the files outside the runtime directory.
func (files shellFiles) appOwned(spec shellSpec) shellFiles {
	out := shellFiles{}
	for p, f := range files {
		if !spec.isRuntime(p) {
			out[p] = f
		}
	}
	return out
}

// renderShell is the shell grmob would copy into this app: the files under src
// minus spec.skip, with the app's identity patches applied, held in memory.
//
// In memory because every later step compares against it — the hash for the
// record, the runtime sync, the upgrade's three-way classification — and a
// shell is about a megabyte, most of it the Gradle wrapper's jar.
//
// lenient skips a patch that does not apply instead of failing. It is for
// re-rendering an older release's shell as a merge base (see reconstructBase):
// this command's patches are written against the current shells, and a patch
// whose anchor an older shell lacks (the alarm declarations, say) had nothing
// to change there. A base that comes out slightly wrong only costs a merge
// where an update would have done.
func renderShell(src string, spec shellSpec, patches []patch, lenient bool) (shellFiles, error) {
	files := shellFiles{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != "." && spec.skipped(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // directories are implied by paths; no symlinks in a shell
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[rel] = shellFile{data: b, mode: spec.modeFor(rel)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, p := range patches {
		f, ok := files[p.file]
		if !ok {
			if lenient {
				continue
			}
			return nil, fmt.Errorf("setting the app's identity in %s/%s: the shell has no such file (this grmob's shell does not match this command)", spec.dir, p.file)
		}
		out, err := p.apply(string(f.data))
		if err != nil {
			if lenient {
				continue
			}
			return nil, fmt.Errorf("setting the app's identity in %s/%s: %w (this grmob's shell does not match this command)", spec.dir, p.file, err)
		}
		f.data = []byte(out)
		files[p.file] = f
	}
	return files, nil
}

// readTree reads every regular file under dir, keyed by slash path relative
// to dir. A missing dir is an empty tree, not an error: a shell with no
// runtime directory yet, or no pristine copy, is an ordinary state.
func readTree(dir string) (shellFiles, error) {
	files := shellFiles{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipAll
			}
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if info.Mode()&0o100 != 0 {
			mode = 0o755
		}
		files[filepath.ToSlash(rel)] = shellFile{data: b, mode: mode}
		return nil
	})
	return files, err
}

// readShellFile reads one file of the app's shell, nil when it is absent.
func readShellFile(dst, rel string) (*shellFile, error) {
	p := filepath.Join(dst, filepath.FromSlash(rel))
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		// A directory where grmob has a file. Reported as present-and-
		// different, so it is never silently replaced.
		return &shellFile{data: []byte("(not a regular file)"), mode: info.Mode()}, nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	mode := fs.FileMode(0o644)
	if info.Mode()&0o100 != 0 {
		mode = 0o755
	}
	return &shellFile{data: b, mode: mode}, nil
}

// writeShellFile writes f at dir/rel, creating its parents.
//
// The old file is removed first: one copied from the read-only module cache by
// an older version of this command may lack write permission.
func writeShellFile(dir, rel string, f shellFile) error {
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	_ = os.Remove(p)
	return os.WriteFile(p, f.data, f.mode)
}

// removeAndPrune deletes dir/rel and then each parent directory it leaves
// empty, stopping at dir. A Kotlin package directory emptied by a rename
// upstream should not linger as an empty folder in the app's tree.
func removeAndPrune(dir, rel string) error {
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for parent := filepath.Dir(p); parent != dir && strings.HasPrefix(parent, dir); parent = filepath.Dir(parent) {
		if os.Remove(parent) != nil {
			break // not empty (or not ours to remove): stop climbing
		}
	}
	return nil
}

// appOwnedHash is the record's content hash: the app-owned files of a
// rendered shell, each by path, mode and content, in path order.
//
// The runtime directory is left out because it never drifts for long: the
// next build's sync puts it right. Including it would make every grmob
// release that touches only the renderer look like a shell the app has to
// upgrade.
func appOwnedHash(files shellFiles, spec shellSpec) string {
	h := sha256.New()
	for _, rel := range files.sortedPaths() {
		if spec.isRuntime(rel) {
			continue
		}
		f := files[rel]
		sum := sha256.Sum256(f.data)
		fmt.Fprintf(h, "%s\x00%o\x00%x\n", rel, f.mode.Perm(), sum)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// shellStamp is the record file, .grmob-shell:
//
//	v0.9.0                  line 1: the grmob the shell was copied from
//	sha256:3f2a…            line 2: appOwnedHash of what was copied
//
// Line 1 alone is the format every earlier grmob wrote, so an old record
// parses as a stamp with no hash (see migrateStamp).
type shellStamp struct {
	version string
	hash    string
}

func parseStamp(b []byte) shellStamp {
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	s := shellStamp{version: strings.TrimSpace(lines[0])}
	if len(lines) > 1 {
		s.hash = strings.TrimSpace(lines[1])
	}
	return s
}

func (s shellStamp) encode() []byte {
	return []byte(s.version + "\n" + s.hash + "\n")
}

// readStamp reads dst's record. ok is false when there is none: a shell the
// app made or adopted by hand, which grmob leaves entirely alone.
func readStamp(dst string) (stamp shellStamp, ok bool, err error) {
	b, err := os.ReadFile(filepath.Join(dst, shellRecord))
	if errors.Is(err, fs.ErrNotExist) {
		return shellStamp{}, false, nil
	}
	if err != nil {
		return shellStamp{}, false, err
	}
	return parseStamp(b), true, nil
}

// isRelease reports whether a recorded version names an immutable module
// version (a release or a pseudo-version) rather than a replace directory,
// whose contents change without the string changing.
func isRelease(version string) bool {
	return strings.HasPrefix(version, "v")
}

// runtimeChange is one file the runtime sync added, updated or removed.
type runtimeChange struct {
	rel, what string
}

// syncRuntime makes dst's runtime directory an exact copy of the rendered
// shell's: files that differ are rewritten, missing ones written, and files
// grmob does not have removed. With dryRun it only reports what it would do,
// which is how `grmob upgrade -diff` and doctor describe the next build.
func syncRuntime(dst string, files shellFiles, spec shellSpec, dryRun bool) ([]runtimeChange, error) {
	if spec.runtime == "" {
		return nil, nil
	}
	have, err := readTree(filepath.Join(dst, filepath.FromSlash(spec.runtime)))
	if err != nil {
		return nil, err
	}
	var changes []runtimeChange
	for _, rel := range files.sortedPaths() {
		if !spec.isRuntime(rel) {
			continue
		}
		f := files[rel]
		cur, ok := have[strings.TrimPrefix(rel, spec.runtime+"/")]
		switch {
		case !ok:
			changes = append(changes, runtimeChange{rel, "added"})
		case string(cur.data) != string(f.data) || cur.mode != f.mode:
			changes = append(changes, runtimeChange{rel, "updated"})
		default:
			continue
		}
		if !dryRun {
			if err := writeShellFile(dst, rel, f); err != nil {
				return changes, err
			}
		}
	}
	for _, name := range have.sortedPaths() {
		rel := spec.runtime + "/" + name
		if _, ok := files[rel]; ok {
			continue
		}
		changes = append(changes, runtimeChange{rel, "removed"})
		if !dryRun {
			if err := removeAndPrune(dst, rel); err != nil {
				return changes, err
			}
		}
	}
	return changes, nil
}

// printRuntimeChanges lists what a sync did, one line a file, so an edit
// overwritten in the runtime directory is at least named.
func printRuntimeChanges(spec shellSpec, version string, changes []runtimeChange) {
	if len(changes) == 0 {
		return
	}
	fmt.Printf("Synced %s/%s/ with grmob %s:\n", spec.dir, spec.runtime, version)
	for _, c := range changes {
		fmt.Printf("  %-8s %s\n", c.what, strings.TrimPrefix(c.rel, spec.runtime+"/"))
	}
}

// writeBase replaces dst's pristine copy with the app-owned files of a
// render. The new copy is assembled beside the old one and renamed into
// place, so an interruption leaves either copy whole, never a mix.
func writeBase(dst string, files shellFiles, spec shellSpec) error {
	next, err := os.MkdirTemp(dst, shellBaseDir+"-next-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(next)
	for rel, f := range files.appOwned(spec) {
		if err := writeShellFile(next, rel, f); err != nil {
			return err
		}
	}
	return swapDir(next, filepath.Join(dst, shellBaseDir))
}

// swapDir puts the directory next at path, replacing whatever is there.
func swapDir(next, path string) error {
	old := path + "-old"
	_ = os.RemoveAll(old)
	if fileExists(path) {
		if err := os.Rename(path, old); err != nil {
			return err
		}
	}
	if err := os.Rename(next, path); err != nil {
		return err
	}
	return os.RemoveAll(old)
}

// migrateStamp completes a record written before the hash existed.
//
// When the recorded version is go.mod's, and a release (immutable), the shell
// was copied from exactly the files grmob would copy today: the render is the
// base, and both the pristine copy and the hash can be written now without
// asking anyone. When the versions differ, only `grmob upgrade` can tell edits
// from upgrades (it re-renders the recorded release as the base), so the
// record is left for it.
func migrateStamp(dst string, stamp shellStamp, version string, files shellFiles, spec shellSpec) (shellStamp, error) {
	if stamp.hash != "" || stamp.version != version || !isRelease(version) {
		return stamp, nil
	}
	if err := writeBase(dst, files, spec); err != nil {
		return stamp, err
	}
	stamp.hash = appOwnedHash(files, spec)
	return stamp, os.WriteFile(filepath.Join(dst, shellRecord), stamp.encode(), 0o644)
}

// shellDrift lists the app-owned files where grmob's shell for this app has
// moved on from what was copied: against the pristine copy when there is one
// (grmob's changes, whatever the app did), otherwise against the app's files
// (which mixes grmob's changes with the app's edits, and is said to).
func shellDrift(dst string, files shellFiles, spec shellSpec) (changed []string, againstBase bool, err error) {
	next := files.appOwned(spec)
	base, err := readTree(filepath.Join(dst, shellBaseDir))
	if err != nil {
		return nil, false, err
	}
	if len(base) > 0 {
		for _, rel := range unionPaths(base, next) {
			if !sameFile(ptr(base, rel), ptr(next, rel)) {
				changed = append(changed, rel)
			}
		}
		return changed, true, nil
	}
	for _, rel := range next.sortedPaths() {
		app, err := readShellFile(dst, rel)
		if err != nil {
			return nil, false, err
		}
		f := next[rel]
		if !sameFile(app, &f) {
			changed = append(changed, rel)
		}
	}
	return changed, false, nil
}

// unionPaths is every path in either tree, sorted.
func unionPaths(a, b shellFiles) []string {
	seen := map[string]bool{}
	var out []string
	for _, files := range []shellFiles{a, b} {
		for p := range files {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ptr returns the file at rel, or nil when the tree has none.
func ptr(files shellFiles, rel string) *shellFile {
	if f, ok := files[rel]; ok {
		return &f
	}
	return nil
}

// sameFile compares content, with absence equal only to absence. Modes are
// left out: a mode is restated on every write (spec.executable), and a
// checkout on a filesystem that drops the execute bit should not read as an
// edit of gradlew.
func sameFile(a, b *shellFile) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return string(a.data) == string(b.data)
}

// listSome names up to n items and counts the rest.
func listSome(items []string, n int) string {
	if len(items) <= n {
		return strings.Join(items, ", ")
	}
	return strings.Join(items[:n], ", ") + fmt.Sprintf(" and %d more", len(items)-n)
}
