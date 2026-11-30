package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// `grmob upgrade` brings a vendored shell's app-owned files up to the shell
// go.mod's grmob makes for this app, without overwriting the app's edits
// (plan C5, N-141). The runtime directory needs no command — every native
// build syncs it — so this is about everything else grmob copied.
//
// # The three-way rule
//
// Each file grmob ever copied (the pristine copy's paths, plus the new
// shell's) is compared three ways:
//
//	base   what grmob copied           android/.grmob-base/<path>
//	yours  what the app has now        android/<path>
//	next   what grmob would copy today  rendered from go.mod's grmob
//
//	yours = next                 current   nothing to do
//	yours = base, next ≠ base    update    grmob changed it, you did not: take grmob's
//	                             (remove   when grmob dropped it)
//	yours ≠ base, next = base    keep      you changed it, grmob did not
//	yours ≠ base, next ≠ base    merge     both did: a three-way merge, conflicts marked
//
// A file the app added itself is in neither base nor next, so it is never
// listed. "Changed" includes added and deleted: a file you deleted and grmob
// left alone stays deleted.
//
// # Where the base comes from
//
// The pristine copy, when there is one. A shell copied by an older grmob has
// none, only a record naming the release it came from; that release's shell is
// fetched (`go mod download`, almost always a module-cache hit) and rendered
// for this app as the base. A shell copied from a replace directory has no
// fetchable release, so there is no base: -diff still shows how the shell
// differs from grmob's, and applying is refused, because an edit cannot be
// told from an upgrade.
//
// # Why git merge-file for the merges
//
// A three-way merge with conflict markers is what every developer already
// knows how to resolve, and git's implementation is the one their editor
// highlights. git is needed only when a file needs merging, and checked
// before anything is written: an upgrade either applies whole or not at all.
func cmdUpgrade(args []string) error {
	fset := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	diff := fset.Bool("diff", false, "show what would change, with diffs, and write nothing")
	fset.Usage = func() {
		fmt.Fprintln(fset.Output(), "usage: grmob upgrade [-diff] [android|ios ...]")
		fmt.Fprintln(fset.Output(), "\nBrings the app's copies of grmob's native shells up to go.mod's grmob,\nkeeping your edits (default: every shell the app has).")
		fset.PrintDefaults()
	}
	if err := fset.Parse(args); err != nil {
		return err
	}
	root, cfg, err := appContext()
	if err != nil {
		return err
	}

	type target struct {
		spec    shellSpec
		patches []patch
	}
	all := map[string]target{
		androidShell.dir: {androidShell, androidPatches(cfg)},
		iosShell.dir:     {iosShell, iosPatches(cfg)},
	}
	var targets []target
	if fset.NArg() == 0 {
		// Every shell grmob copied. One without a record was made or adopted
		// by hand: named explicitly it is an error (planShell says why), but
		// it should not stop the default run from upgrading the other.
		for _, name := range []string{androidShell.dir, iosShell.dir} {
			dir := filepath.Join(root, name)
			if !fileExists(dir) {
				continue
			}
			if _, recorded, _ := readStamp(dir); !recorded {
				fmt.Printf("%s/ has no %s record (made or adopted by hand), so it is left alone.\n", name, shellRecord)
				continue
			}
			targets = append(targets, all[name])
		}
		if len(targets) == 0 {
			fmt.Println("This app has no android/ or ios/ shell yet: the first `go tool grmob android` or `go tool grmob ios` copies one.")
		}
	}
	for _, name := range fset.Args() {
		t, ok := all[strings.TrimSuffix(name, "/")]
		if !ok {
			return fmt.Errorf("upgrade: unknown shell %q (android or ios)", name)
		}
		if !fileExists(filepath.Join(root, t.spec.dir)) {
			return fmt.Errorf("upgrade: this app has no %s/ yet; `go tool grmob %s` copies it", t.spec.dir, t.spec.dir)
		}
		targets = append(targets, t)
	}

	for _, t := range targets {
		plan, err := planUpgrade(root, t.spec, t.patches)
		if err != nil {
			return err
		}
		plan.print(*diff)
		if !*diff {
			if err := plan.apply(); err != nil {
				return err
			}
		}
	}

	// The host page is the other file grmob copies once. It has no pristine
	// copy (see cmdWeb), so it is only mentioned here, with its own remedy.
	if state, version, err := hostPageStatus(root, cfg); err == nil && state == hostPageDiffers {
		fmt.Printf("\nAlso: %s differs from the page grmob %s scaffolds (an older page, or your edits).\n"+
			"`go tool grmob web -refresh` re-renders it (overwriting edits; commit first).\n", hostPagePath, version)
	}
	return nil
}

// upgradeAction is what the three-way rule says for one file.
type upgradeAction int

const (
	actCurrent upgradeAction = iota // yours = next
	actUpdate                       // grmob changed or added it; you did not
	actRemove                       // grmob dropped it; you did not edit it
	actKeep                         // you changed it; grmob did not
	actMerge                        // both changed it
	actUnknown                      // no base: differs, cause unknown
)

var actionNames = map[upgradeAction]string{
	actUpdate: "update", actRemove: "remove", actKeep: "keep", actMerge: "merge", actUnknown: "differs",
}

// classify applies the three-way rule to one file; nil is absent.
func classify(base, yours, next *shellFile, haveBase bool) upgradeAction {
	switch {
	case sameFile(yours, next):
		return actCurrent
	case !haveBase:
		return actUnknown
	case sameFile(yours, base) && next == nil:
		return actRemove
	case sameFile(yours, base):
		return actUpdate
	case sameFile(next, base):
		return actKeep
	default:
		return actMerge
	}
}

// upgradeEntry is one file that is not current.
type upgradeEntry struct {
	rel               string
	act               upgradeAction
	base, yours, next *shellFile
}

// upgradePlan is everything `grmob upgrade` would do to one shell.
type upgradePlan struct {
	spec       shellSpec
	dst        string
	stamp      shellStamp // the record as found
	version    string     // go.mod's grmob
	baseSource string     // where the base came from; "" when there is none
	files      shellFiles // the shell grmob makes today, runtime included
	entries    []upgradeEntry
	runtime    []runtimeChange // what the next build's runtime sync would do
}

// planUpgrade compares one shell three ways and decides, writing nothing.
func planUpgrade(root string, spec shellSpec, patches []patch) (*upgradePlan, error) {
	src, err := grmobDir(root)
	if err != nil {
		return nil, err
	}
	version, err := grmobVersion(root)
	if err != nil {
		return nil, err
	}
	return planShell(filepath.Join(root, spec.dir), filepath.Join(src, spec.dir), version, spec, patches)
}

// planShell is planUpgrade once go.mod's grmob is resolved: the shell at dst
// against the one at src, which is grmob version's.
func planShell(dst, src, version string, spec shellSpec, patches []patch) (*upgradePlan, error) {
	stamp, recorded, err := readStamp(dst)
	if err != nil {
		return nil, err
	}
	if !recorded {
		return nil, fmt.Errorf("upgrade: %s/ has no %s record, so grmob did not copy it and has nothing to compare it with.\n"+
			"`go tool grmob %s -refresh` copies grmob's shell over it (overwriting edits; commit first)", spec.dir, shellRecord, spec.dir)
	}
	files, err := renderShell(src, spec, patches, false)
	if err != nil {
		return nil, err
	}
	p := &upgradePlan{spec: spec, dst: dst, stamp: stamp, version: version, files: files}

	base, err := readTree(filepath.Join(dst, shellBaseDir))
	if err != nil {
		return nil, err
	}
	if len(base) > 0 {
		p.baseSource = spec.dir + "/" + shellBaseDir + " (what grmob copied)"
	} else if isRelease(stamp.version) {
		if base, err = reconstructBase(spec, patches, stamp.version); err == nil {
			p.baseSource = "grmob " + stamp.version + "'s shell, rendered for this app"
		} else {
			fmt.Printf("note: could not fetch grmob %s to compare against (%v)\n", stamp.version, err)
		}
	}
	haveBase := p.baseSource != ""

	next := files.appOwned(spec)
	paths := next.sortedPaths()
	if haveBase {
		paths = unionPaths(base, next)
	}
	for _, rel := range paths {
		yours, err := readShellFile(dst, rel)
		if err != nil {
			return nil, err
		}
		e := upgradeEntry{rel: rel, base: ptr(base, rel), yours: yours, next: ptr(next, rel)}
		if e.act = classify(e.base, e.yours, e.next, haveBase); e.act != actCurrent {
			p.entries = append(p.entries, e)
		}
	}
	if p.runtime, err = syncRuntime(dst, files, spec, true); err != nil {
		return nil, err
	}
	return p, nil
}

// reconstructBase renders the shell of an earlier grmob release for this app,
// for a shell whose record predates the pristine copy. The patches are this
// command's, applied leniently (see renderShell).
//
// `go mod download` runs outside the app's module, so fetching an old release
// leaves the app's go.mod and go.sum exactly as they were.
func reconstructBase(spec shellSpec, patches []patch, version string) (shellFiles, error) {
	out, err := output(os.TempDir(), "go", "mod", "download", "-json", grmobModule+"@"+version)
	if err != nil {
		return nil, err
	}
	var mod struct{ Dir, Error string }
	if err := json.Unmarshal([]byte(out), &mod); err != nil {
		return nil, err
	}
	if mod.Error != "" || mod.Dir == "" {
		return nil, errors.New(mod.Error)
	}
	files, err := renderShell(filepath.Join(mod.Dir, spec.dir), spec, patches, true)
	if err != nil {
		return nil, err
	}
	return files.appOwned(spec), nil
}

// print reports the plan: one line per file, and with diffs, what changed.
func (p *upgradePlan) print(diffs bool) {
	fmt.Printf("\n%s/ — copied from grmob %s; go.mod's grmob is %s\n", p.spec.dir, p.stamp.version, p.version)
	if p.baseSource != "" {
		fmt.Printf("  compared with %s\n", p.baseSource)
	} else {
		fmt.Printf("  no copy of what grmob originally copied (it came from a checkout, or predates the record):\n" +
			"  your edits cannot be told from grmob's changes, so files are only listed as differing\n")
	}
	if len(p.entries) == 0 && len(p.runtime) == 0 {
		fmt.Println("  up to date")
		return
	}
	for _, e := range p.entries {
		fmt.Printf("  %-8s %s%s\n", actionNames[e.act], e.rel, p.explain(e))
	}
	if len(p.runtime) > 0 {
		fmt.Printf("  %-8s %s/ (%d files; every build syncs it)\n", "runtime", p.spec.runtime, len(p.runtime))
	}
	if !diffs {
		return
	}
	// Labels say which side is which in words, not only by version: under a
	// replace directive both versions are the same "replace <dir>" string.
	for _, e := range p.entries {
		label := p.spec.dir + "/" + e.rel
		copied := e.rel + " (as copied from grmob " + p.stamp.version + ")"
		now := e.rel + " (grmob " + p.version + " today)"
		yours := label + " (yours)"
		switch e.act {
		case actUpdate, actRemove:
			fmt.Printf("\n%s: grmob's change\n%s", label, unifiedDiff(copied, now, data(e.base), data(e.next)))
		case actMerge:
			fmt.Printf("\n%s: grmob's change\n%s", label, unifiedDiff(copied, now, data(e.base), data(e.next)))
			fmt.Printf("%s: your change\n%s", label, unifiedDiff(copied, yours, data(e.base), data(e.yours)))
		case actUnknown:
			fmt.Printf("\n%s: yours → grmob's\n%s", label, unifiedDiff(yours, now, data(e.yours), data(e.next)))
		}
	}
}

// explain is the short reason printed after a file's action.
func (p *upgradePlan) explain(e upgradeEntry) string {
	switch {
	case e.act == actUpdate && e.yours == nil:
		return "   (new in grmob)"
	case e.act == actKeep && e.yours == nil:
		return "   (you deleted it; grmob's is unchanged)"
	case e.act == actKeep:
		return "   (yours; grmob's is unchanged)"
	case e.act == actMerge && e.yours == nil:
		return "   (you deleted it; grmob changed it — left deleted)"
	case e.act == actMerge && e.next == nil:
		return "   (grmob dropped it; you edited it — kept)"
	case e.act == actMerge && e.base == nil:
		return "   (new in grmob; you have your own file there)"
	}
	return ""
}

func data(f *shellFile) []byte {
	if f == nil {
		return nil
	}
	return f.data
}

// apply carries the plan out. Everything that can fail without writing —
// the missing base, a missing git, a merge git refuses — fails first, so an
// upgrade lands whole or not at all; the record is written last, so an
// interrupted one is re-planned from the old record next time.
func (p *upgradePlan) apply() error {
	// Nothing to bring in and a record that already says so: write nothing.
	// A record without a hash, or from another version, is still rewritten
	// below, which is how an up-to-date shell gets its first pristine copy.
	if len(p.entries) == 0 && len(p.runtime) == 0 &&
		p.stamp == (shellStamp{version: p.version, hash: appOwnedHash(p.files, p.spec)}) &&
		fileExists(filepath.Join(p.dst, shellBaseDir)) {
		return nil
	}
	if p.baseSource == "" {
		if len(p.entries) == 0 {
			return p.finish(nil)
		}
		return fmt.Errorf("upgrade: %s/ differs from grmob %s's shell in %d file(s), and there is no copy of what grmob\n"+
			"originally copied to tell your edits from grmob's changes. Review them with\n"+
			"  go tool grmob upgrade -diff %s\n"+
			"then either port the changes by hand, or take grmob's shell whole (commit first; it overwrites edits):\n"+
			"  go tool grmob %s -refresh",
			p.spec.dir, p.version, len(p.entries), p.spec.dir, p.spec.dir)
	}

	// Merge first, in memory: the step that can refuse.
	merged := map[string][]byte{}
	conflicts := map[string]int{}
	for _, e := range p.entries {
		if e.act != actMerge || e.yours == nil || e.next == nil {
			continue
		}
		if _, err := exec.LookPath("git"); err != nil {
			return fmt.Errorf("upgrade: %s/%s was changed by both you and grmob, and merging it needs git (git merge-file), which is not on PATH.\n"+
				"Install git, or use -diff and port grmob's changes by hand", p.spec.dir, e.rel)
		}
		out, n, err := mergeFile(e.yours.data, data(e.base), e.next.data, [3]string{
			p.spec.dir + "/" + e.rel + " (yours)", "grmob " + p.stamp.version, "grmob " + p.version,
		})
		if err != nil {
			return fmt.Errorf("upgrade: merging %s/%s: %w", p.spec.dir, e.rel, err)
		}
		merged[e.rel], conflicts[e.rel] = out, n
	}

	for _, e := range p.entries {
		switch e.act {
		case actUpdate:
			if err := writeShellFile(p.dst, e.rel, *e.next); err != nil {
				return err
			}
		case actRemove:
			if err := removeAndPrune(p.dst, e.rel); err != nil {
				return err
			}
		case actMerge:
			out, ok := merged[e.rel]
			if !ok {
				continue // deleted by you, or dropped by grmob: kept as you have it
			}
			if err := writeShellFile(p.dst, e.rel, shellFile{data: out, mode: e.next.mode}); err != nil {
				return err
			}
		}
	}
	return p.finish(conflicts)
}

// finish syncs the runtime, moves the pristine copy and the record to the
// new shell, and reports. After it, a file left with conflict markers reads
// as "yours" (it differs from the new base), which is what it is.
func (p *upgradePlan) finish(conflicts map[string]int) error {
	changes, err := syncRuntime(p.dst, p.files, p.spec, false)
	if err != nil {
		return err
	}
	printRuntimeChanges(p.spec, p.version, changes)
	if err := writeBase(p.dst, p.files, p.spec); err != nil {
		return err
	}
	stamp := shellStamp{version: p.version, hash: appOwnedHash(p.files, p.spec)}
	if err := os.WriteFile(filepath.Join(p.dst, shellRecord), stamp.encode(), 0o644); err != nil {
		return err
	}

	var marked []string
	for rel, n := range conflicts {
		if n > 0 {
			marked = append(marked, fmt.Sprintf("%s/%s (%d)", p.spec.dir, rel, n))
		}
	}
	fmt.Printf("  %s/ now records grmob %s.\n", p.spec.dir, p.version)
	if len(marked) > 0 {
		fmt.Printf("  Conflicts to resolve (marked <<<<<<< … >>>>>>> in the file): %s\n", strings.Join(marked, ", "))
	}
	return nil
}

// mergeFile three-way merges yours and next over base with git merge-file,
// returning the merged text and the number of conflicts git marked in it.
func mergeFile(yours, base, next []byte, labels [3]string) ([]byte, int, error) {
	dir, err := os.MkdirTemp("", "grmob-merge-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(dir)
	paths := [3]string{filepath.Join(dir, "yours"), filepath.Join(dir, "base"), filepath.Join(dir, "next")}
	for i, b := range [][]byte{yours, base, next} {
		if err := os.WriteFile(paths[i], b, 0o644); err != nil {
			return nil, 0, err
		}
	}
	cmd := exec.Command("git", "merge-file", "-p",
		"-L", labels[0], "-L", labels[1], "-L", labels[2],
		paths[0], paths[1], paths[2])
	out, err := cmd.Output()
	if err == nil {
		return out, 0, nil
	}
	// git merge-file exits with the number of conflicts (capped at 127), and
	// negative — 255 to a shell — on an error such as a binary file.
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() > 0 && ee.ExitCode() < 128 {
		return out, ee.ExitCode(), nil
	}
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		return nil, 0, fmt.Errorf("git merge-file: %s", strings.TrimSpace(string(ee.Stderr)))
	}
	return nil, 0, fmt.Errorf("git merge-file: %w", err)
}
