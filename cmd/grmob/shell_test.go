package main

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Plan C5 (N-141): the runtime directory follows go.mod's grmob on every
// build, the app-owned files only through `grmob upgrade`, which keeps edits.

// runtimeShell is a shellSpec shaped like the real ones: an identity file, a
// runtime directory, and build state that is skipped.
var runtimeShell = shellSpec{dir: "android", skip: []string{"build"}, executable: []string{"gradlew"}, runtime: "rt"}

// writeTree writes files (slash path → content) under dir; "" deletes.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if body == "" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestShellRuntimeDirsAreReal holds the two runtime paths to the shells in this
// repository, and keeps the identity patches out of them: a runtime file is
// mirrored byte for byte, so a patch there would be undone by the next sync.
func TestShellRuntimeDirsAreReal(t *testing.T) {
	cfg := appConfig{Name: "X", ID: "com.example.x", Alarms: true}
	for _, tc := range []struct {
		spec    shellSpec
		patches []patch
	}{{androidShell, androidPatches(cfg)}, {iosShell, iosPatches(cfg)}} {
		dir := filepath.Join(repoRoot, tc.spec.dir, filepath.FromSlash(tc.spec.runtime))
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) == 0 {
			t.Errorf("%s runtime %q: %v (%d entries)", tc.spec.dir, tc.spec.runtime, err, len(entries))
		}
		for _, p := range tc.patches {
			if tc.spec.isRuntime(p.file) {
				t.Errorf("%s: identity patch on %s, inside the synced runtime directory", tc.spec.dir, p.file)
			}
		}
	}
}

func TestStampReadsBothFormats(t *testing.T) {
	if s := parseStamp([]byte("v0.8.1\n")); s.version != "v0.8.1" || s.hash != "" {
		t.Errorf("old record: %+v", s)
	}
	want := shellStamp{version: "replace /src/grmob", hash: "sha256:ab"}
	if s := parseStamp(want.encode()); s != want {
		t.Errorf("round trip: %+v", s)
	}
}

// The hash is of the app-owned files: a renderer-only release does not read
// as a shell the app has to upgrade, while a content or mode change does.
func TestAppOwnedHashCoversWhatTheAppOwns(t *testing.T) {
	base := shellFiles{
		"app/build.gradle": {data: []byte("id\n"), mode: 0o644},
		"gradlew":          {data: []byte("#!/bin/sh\n"), mode: 0o755},
		"rt/R.kt":          {data: []byte("r1\n"), mode: 0o644},
	}
	h := appOwnedHash(base, runtimeShell)
	with := func(rel string, f shellFile) shellFiles {
		out := maps.Clone(base)
		out[rel] = f
		return out
	}
	if appOwnedHash(with("rt/R.kt", shellFile{data: []byte("r2\n"), mode: 0o644}), runtimeShell) != h {
		t.Error("a runtime change moved the hash")
	}
	if appOwnedHash(with("app/build.gradle", shellFile{data: []byte("id2\n"), mode: 0o644}), runtimeShell) == h {
		t.Error("an app-owned content change did not move the hash")
	}
	if appOwnedHash(with("gradlew", shellFile{data: []byte("#!/bin/sh\n"), mode: 0o644}), runtimeShell) == h {
		t.Error("a mode change did not move the hash")
	}
}

// The runtime sync mirrors grmob's directory — updated, added and removed
// files — and touches nothing outside it.
func TestRuntimeSyncMirrorsGrmob(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{
		"app/build.gradle": "applicationId \"com.grmob.app\"\n",
		"rt/Renderer.kt":   "v1\n",
		"rt/Old.kt":        "old\n",
		"rt/deep/Keep.kt":  "keep\n",
	})
	if err := installShell(src, dst, "v1", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	// The app edits its own file, and puts a local edit in the runtime.
	writeTree(t, dst, map[string]string{
		"app/build.gradle": "applicationId \"com.example.notes\" // edited\n",
		"rt/Renderer.kt":   "local edit\n",
	})
	// grmob's next release renames Old.kt and changes the renderer.
	writeTree(t, src, map[string]string{"rt/Renderer.kt": "v2\n", "rt/Old.kt": "", "rt/New.kt": "new\n"})

	files, err := renderShell(src, runtimeShell, identity, false)
	if err != nil {
		t.Fatal(err)
	}
	dry, err := syncRuntime(dst, files, runtimeShell, true)
	if err != nil || len(dry) != 3 {
		t.Fatalf("dry run: %v %v", dry, err)
	}
	if read(t, filepath.Join(dst, "rt/Renderer.kt")) != "local edit\n" {
		t.Fatal("a dry run wrote")
	}
	changes, err := syncRuntime(dst, files, runtimeShell, false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range changes {
		got[c.rel] = c.what
	}
	want := map[string]string{"rt/New.kt": "added", "rt/Renderer.kt": "updated", "rt/Old.kt": "removed"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %q, want %q (all: %v)", k, got[k], v, got)
		}
	}
	if read(t, filepath.Join(dst, "rt/Renderer.kt")) != "v2\n" || fileExists(filepath.Join(dst, "rt/Old.kt")) {
		t.Error("the runtime is not grmob's")
	}
	if read(t, filepath.Join(dst, "rt/deep/Keep.kt")) != "keep\n" {
		t.Error("an unchanged runtime file was disturbed")
	}
	if !strings.Contains(read(t, filepath.Join(dst, "app/build.gradle")), "edited") {
		t.Error("the sync wrote an app-owned file")
	}
	if again, _ := syncRuntime(dst, files, runtimeShell, false); len(again) != 0 {
		t.Errorf("a second sync changed %v", again)
	}
}

// An old one-line record at go.mod's release is completed in place: the
// render is what was copied, so it becomes the pristine copy, and the hash is
// recorded. At another version, or under a replace, it is left for upgrade.
func TestMigrateStampCompletesAnOldRecordAtTheSameRelease(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{"app/build.gradle": "applicationId \"com.grmob.app\"\n", "rt/R.kt": "r\n"})
	if err := installShell(src, dst, "v1.0.0", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	// Turn it into what an older grmob left: a version line, no base.
	writeTree(t, dst, map[string]string{shellRecord: "v1.0.0\n"})
	if err := os.RemoveAll(filepath.Join(dst, shellBaseDir)); err != nil {
		t.Fatal(err)
	}
	files, err := renderShell(src, runtimeShell, identity, false)
	if err != nil {
		t.Fatal(err)
	}

	for _, version := range []string{"v1.1.0", "replace /src/grmob"} {
		s, err := migrateStamp(dst, parseStamp([]byte("v1.0.0\n")), version, files, runtimeShell)
		if err != nil || s.hash != "" || fileExists(filepath.Join(dst, shellBaseDir)) {
			t.Errorf("%s: migrated %+v %v", version, s, err)
		}
	}
	s, err := migrateStamp(dst, parseStamp([]byte("v1.0.0\n")), "v1.0.0", files, runtimeShell)
	if err != nil || s.hash != appOwnedHash(files, runtimeShell) {
		t.Fatalf("not migrated: %+v %v", s, err)
	}
	if read(t, filepath.Join(dst, shellBaseDir, "app/build.gradle")) != read(t, filepath.Join(dst, "app/build.gradle")) {
		t.Error("the pristine copy is not what was copied")
	}
	if fileExists(filepath.Join(dst, shellBaseDir, "rt")) {
		t.Error("the pristine copy holds runtime files")
	}
	if got := parseStamp([]byte(read(t, filepath.Join(dst, shellRecord)))); got != s {
		t.Errorf("record on disk %+v, want %+v", got, s)
	}
}

// A record from a replace directory (no hash, a version that never changes)
// over files that already equal grmob's render is re-recorded on the next
// build, pristine copy included, rather than noted as differing forever.
// Once one file differs, the build notes it and writes nothing.
func TestFollowShellReRecordsAShellThatAlreadyMatches(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{"app/build.gradle": "applicationId \"com.grmob.app\"\n", "rt/R.kt": "r\n"})
	if err := installShell(src, dst, "replace /old/checkout", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dst, map[string]string{shellRecord: "replace /old/checkout\n"})
	if err := os.RemoveAll(filepath.Join(dst, shellBaseDir)); err != nil {
		t.Fatal(err)
	}
	files, err := renderShell(src, runtimeShell, identity, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := followShell(dst, "replace /new/checkout", parseStamp([]byte("replace /old/checkout\n")), files, runtimeShell); err != nil {
		t.Fatal(err)
	}
	got := parseStamp([]byte(read(t, filepath.Join(dst, shellRecord))))
	if got.version != "replace /new/checkout" || got.hash != appOwnedHash(files, runtimeShell) {
		t.Errorf("not re-recorded: %+v", got)
	}
	if !fileExists(filepath.Join(dst, shellBaseDir, "app/build.gradle")) {
		t.Error("no pristine copy written")
	}

	writeTree(t, src, map[string]string{"app/build.gradle": "applicationId \"com.grmob.app\" // grmob's change\n"})
	files2, err := renderShell(src, runtimeShell, identity, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := followShell(dst, "replace /new/checkout", got, files2, runtimeShell); err != nil {
		t.Fatal(err)
	}
	if after := parseStamp([]byte(read(t, filepath.Join(dst, shellRecord)))); after != got {
		t.Errorf("a shell that differs was re-recorded: %+v", after)
	}
	if strings.Contains(read(t, filepath.Join(dst, "app/build.gradle")), "grmob's change") {
		t.Error("a build wrote an app-owned file")
	}
}

func TestClassifyIsTheThreeWayRule(t *testing.T) {
	f := func(s string) *shellFile { return &shellFile{data: []byte(s)} }
	for _, c := range []struct {
		name              string
		base, yours, next *shellFile
		haveBase          bool
		want              upgradeAction
	}{
		{"untouched everywhere", f("a"), f("a"), f("a"), true, actCurrent},
		{"grmob changed it", f("a"), f("a"), f("b"), true, actUpdate},
		{"grmob added it", nil, nil, f("b"), true, actUpdate},
		{"grmob dropped it", f("a"), f("a"), nil, true, actRemove},
		{"you changed it", f("a"), f("y"), f("a"), true, actKeep},
		{"you deleted it", f("a"), nil, f("a"), true, actKeep},
		{"both changed it", f("a"), f("y"), f("b"), true, actMerge},
		{"both made the same change", f("a"), f("b"), f("b"), true, actCurrent},
		{"you deleted what grmob changed", f("a"), nil, f("b"), true, actMerge},
		{"grmob dropped what you changed", f("a"), f("y"), nil, true, actMerge},
		{"no base, differs", nil, f("y"), f("b"), false, actUnknown},
		{"no base, same", nil, f("b"), f("b"), false, actCurrent},
	} {
		if got := classify(c.base, c.yours, c.next, c.haveBase); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// The whole upgrade on a small shell: each arm of the three-way rule, applied,
// with the app's own file left alone and the record moved on. Re-planning
// afterwards finds only the app's edits.
func TestUpgradeAppliesTheThreeWayRule(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git merge-file is needed for the merges")
	}
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{
		"app/build.gradle": "applicationId \"com.grmob.app\"\n",
		"update.txt":       "1\n2\n3\n",
		"same.txt":         "same\n",
		"gone.txt":         "old\n",
		"merge.txt":        "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\n",
		"conflict.txt":     "a\nb\nc\n",
		"rt/R.kt":          "r1\n",
	})
	if err := installShell(src, dst, "v1.0.0", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dst, map[string]string{
		"merge.txt":    "L1 (yours)\nl2\nl3\nl4\nl5\nl6\nl7\nl8\n",
		"conflict.txt": "a\nB (yours)\nc\n",
		"own.txt":      "the app's own\n",
	})
	writeTree(t, src, map[string]string{
		"update.txt":   "1\n2\n3\n4\n",
		"gone.txt":     "",
		"new.txt":      "new\n",
		"merge.txt":    "l1\nl2\nl3\nl4\nl5\nl6\nl7\nL8 (grmob)\n",
		"conflict.txt": "a\nB (grmob)\nc\n",
		"rt/R.kt":      "r2\n",
	})

	p, err := planShell(dst, src, "v1.1.0", runtimeShell, identity)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]upgradeAction{}
	for _, e := range p.entries {
		got[e.rel] = e.act
	}
	want := map[string]upgradeAction{
		"update.txt": actUpdate, "new.txt": actUpdate, "gone.txt": actRemove,
		"merge.txt": actMerge, "conflict.txt": actMerge,
	}
	if len(got) != len(want) {
		t.Errorf("planned %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %v, want %v", k, got[k], v)
		}
	}
	if err := p.apply(); err != nil {
		t.Fatal(err)
	}

	if read(t, filepath.Join(dst, "update.txt")) != "1\n2\n3\n4\n" || read(t, filepath.Join(dst, "new.txt")) != "new\n" {
		t.Error("an update did not land")
	}
	if fileExists(filepath.Join(dst, "gone.txt")) {
		t.Error("a file grmob dropped is still there")
	}
	if m := read(t, filepath.Join(dst, "merge.txt")); !strings.Contains(m, "L1 (yours)") || !strings.Contains(m, "L8 (grmob)") || strings.Contains(m, "<<<<<<<") {
		t.Errorf("clean merge:\n%s", m)
	}
	if c := read(t, filepath.Join(dst, "conflict.txt")); !strings.Contains(c, "<<<<<<<") || !strings.Contains(c, "B (yours)") || !strings.Contains(c, "B (grmob)") {
		t.Errorf("conflict not marked:\n%s", c)
	}
	if read(t, filepath.Join(dst, "own.txt")) != "the app's own\n" {
		t.Error("the app's own file was touched")
	}
	if read(t, filepath.Join(dst, "rt/R.kt")) != "r2\n" {
		t.Error("the runtime was not synced")
	}
	stamp := parseStamp([]byte(read(t, filepath.Join(dst, shellRecord))))
	if stamp.version != "v1.1.0" || stamp.hash != appOwnedHash(p.files, runtimeShell) {
		t.Errorf("record %+v", stamp)
	}
	if read(t, filepath.Join(dst, shellBaseDir, "merge.txt")) != "l1\nl2\nl3\nl4\nl5\nl6\nl7\nL8 (grmob)\n" {
		t.Error("the pristine copy did not move to the new shell")
	}

	again, err := planShell(dst, src, "v1.1.0", runtimeShell, identity)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range again.entries {
		if e.act != actKeep {
			t.Errorf("after the upgrade %s is %v, want keep", e.rel, e.act)
		}
	}
	if len(again.entries) != 2 {
		t.Errorf("after the upgrade: %d entries, want the two merged files", len(again.entries))
	}
}

// Without a pristine copy or a release to rebuild one from, an edit cannot be
// told from an upgrade: the plan lists the files as differing, and applying
// refuses before writing anything.
func TestUpgradeWithoutABaseRefuses(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{"app/build.gradle": "applicationId \"com.grmob.app\"\n", "a.txt": "1\n"})
	if err := installShell(src, dst, "replace /src/grmob", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, shellBaseDir)); err != nil {
		t.Fatal(err)
	}
	writeTree(t, src, map[string]string{"a.txt": "2\n"})
	p, err := planShell(dst, src, "replace /src/grmob", runtimeShell, identity)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.entries) != 1 || p.entries[0].act != actUnknown {
		t.Fatalf("entries %+v", p.entries)
	}
	if err := p.apply(); err == nil || !strings.Contains(err.Error(), "-refresh") {
		t.Errorf("apply without a base: %v", err)
	}
	if read(t, filepath.Join(dst, "a.txt")) != "1\n" {
		t.Error("a refused upgrade wrote")
	}
}

// -refresh takes grmob's shell whole, which now includes deleting what grmob
// dropped since the last copy; the app's own files still survive it.
func TestRefreshDeletesWhatGrmobDropped(t *testing.T) {
	src, root := t.TempDir(), t.TempDir()
	dst := filepath.Join(root, "android")
	writeTree(t, src, map[string]string{
		"app/build.gradle": "applicationId \"com.grmob.app\"\n",
		"pkg/Old.kt":       "old\n",
		"rt/Gone.kt":       "gone\n",
	})
	if err := installShell(src, dst, "v1", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dst, map[string]string{"keystore.properties": "mine\n"})
	writeTree(t, src, map[string]string{"pkg/Old.kt": "", "pkg/New.kt": "new\n", "rt/Gone.kt": "", "rt/Here.kt": "here\n"})
	if err := installShell(src, dst, "v2", runtimeShell, identity); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"pkg/Old.kt", "rt/Gone.kt"} {
		if fileExists(filepath.Join(dst, gone)) {
			t.Errorf("%s survived a refresh that dropped it", gone)
		}
	}
	for _, here := range []string{"pkg/New.kt", "rt/Here.kt", "keystore.properties"} {
		if !fileExists(filepath.Join(dst, here)) {
			t.Errorf("%s is missing after the refresh", here)
		}
	}
	if fileExists(filepath.Join(dst, shellBaseDir, "pkg/Old.kt")) {
		t.Error("the pristine copy still lists a dropped file")
	}
}

func TestUnifiedDiff(t *testing.T) {
	a := []byte("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
	b := []byte("one\nTWO\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\n")
	got := unifiedDiff("a", "b", a, b)
	want := "--- a\n+++ b\n" +
		"@@ -1,5 +1,5 @@\n one\n-two\n+TWO\n three\n four\n five\n" +
		"@@ -8,3 +8,4 @@\n eight\n nine\n ten\n+eleven\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if unifiedDiff("a", "b", a, a) != "" {
		t.Error("equal inputs gave a diff")
	}
	if got := unifiedDiff("a", "b", nil, []byte("x\n")); got != "--- a\n+++ b\n@@ -0,0 +1,1 @@\n+x\n" {
		t.Errorf("from nothing:\n%s", got)
	}
	if got := unifiedDiff("a", "b", []byte("x\n"), nil); got != "--- a\n+++ b\n@@ -1,1 +0,0 @@\n-x\n" {
		t.Errorf("to nothing:\n%s", got)
	}
	if !strings.Contains(unifiedDiff("a", "b", []byte{0, 1}, []byte{0, 2}), "Binary files differ") {
		t.Error("binary content was diffed as text")
	}
}

func TestPickDevice(t *testing.T) {
	listing := "* daemon not running; starting now at tcp:5037\n* daemon started successfully\n" +
		"List of devices attached\n" +
		"emulator-5554          device product:sdk_gphone64_arm64 model:sdk_gphone64_arm64 device:emu64a transport_id:1\n" +
		"R5CX20ABCDE            unauthorized usb:1-1 transport_id:2\n\n"
	devs := parseADBDevices(listing)
	if len(devs) != 2 || devs[0].serial != "emulator-5554" || devs[0].model != "sdk_gphone64_arm64" || devs[1].state != "unauthorized" {
		t.Fatalf("parsed %+v", devs)
	}
	if d, err := pickDevice(devs, ""); err != nil || d.serial != "emulator-5554" {
		t.Errorf("the only ready device: %+v %v", d, err)
	}
	if _, err := pickDevice(devs, "R5CX20ABCDE"); err == nil || !strings.Contains(err.Error(), "USB debugging") {
		t.Errorf("an unauthorized device named: %v", err)
	}
	if _, err := pickDevice(devs, "nope"); err == nil || !strings.Contains(err.Error(), "emulator-5554") {
		t.Errorf("an unknown serial should list what adb sees: %v", err)
	}
	two := append(devs, adbDevice{serial: "emulator-5556", state: "device"})
	if _, err := pickDevice(two, ""); err == nil || !strings.Contains(err.Error(), "-s <serial>") {
		t.Errorf("two ready devices: %v", err)
	}
	if _, err := pickDevice(nil, ""); err == nil || !strings.Contains(err.Error(), "no devices") {
		t.Errorf("none: %v", err)
	}
	for abi, want := range map[string]string{"arm64-v8a\n": "arm64", "x86_64": "amd64", "armeabi-v7a": "arm", "x86": "386"} {
		if got, ok := gomobileArch(abi); !ok || got != want {
			t.Errorf("gomobileArch(%q) = %q", abi, got)
		}
	}
}

// doctor outside an app falls back to defaultCompileSdk, which has to be the
// shell's, or it would send people to install the wrong platform.
func TestDefaultCompileSdkMatchesTheShell(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot, "android", "app", "build.gradle"))
	if err != nil {
		t.Fatal(err)
	}
	m := compileSdkLine.FindSubmatch(b)
	if m == nil {
		t.Fatal("no compileSdk line in android/app/build.gradle")
	}
	if got := string(m[1]); got != strconv.Itoa(defaultCompileSdk) {
		t.Errorf("android/app/build.gradle has compileSdk %s; defaultCompileSdk is %d", got, defaultCompileSdk)
	}
	if compileSdk("") != defaultCompileSdk {
		t.Error("outside an app compileSdk is not the default")
	}
}

// The package hash counts what the go command compiles or embeds and nothing
// it ignores: a test edit does not cost a bind, any other edit does.
func TestHashPackageDir(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"app.go":          "package app\n",
		"app_android.go":  "package app\n",
		"app_test.go":     "package app\n",
		".hidden":         "x",
		"assets/logo.svg": "<svg/>",
	})
	sum := func() string {
		s, err := hashPackageDir(dir, []string{"assets/logo.svg"})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	h := sum()
	writeTree(t, dir, map[string]string{"app_test.go": "package app // edited\n", ".hidden": "y"})
	if sum() != h {
		t.Error("a test or dot-file edit changed the hash")
	}
	writeTree(t, dir, map[string]string{"app_android.go": "package app // edited\n"})
	h2 := sum()
	if h2 == h {
		t.Error("an edit to a platform file did not change the hash")
	}
	writeTree(t, dir, map[string]string{"assets/logo.svg": "<svg></svg>"})
	if sum() == h2 {
		t.Error("an edit to an embedded file did not change the hash")
	}
}

// bindKey over this repository: deterministic, sensitive to the bind's
// arguments, keyed by content for the main module's packages and by version
// for the module cache's.
func TestBindKeyOverThisRepository(t *testing.T) {
	b := bindSpec{goos: "android", tags: []string{"android"}, packages: []string{"./mobile"},
		args: []string{"bind", "-target=android/arm64", "./mobile"}, extra: []string{"ndk test"}}
	k1, err := bindKey(repoRoot, nil, b)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := bindKey(repoRoot, nil, b)
	if err != nil || k1 != k2 {
		t.Fatalf("not deterministic (%v)", err)
	}
	if !strings.Contains(k1, "pkg "+grmobModule+"/core sha256:") {
		t.Errorf("the main module's core is not keyed by content:\n%s", k1)
	}
	if !strings.Contains(k1, "tools golang.org/x/mobile v") {
		t.Errorf("no x/mobile version:\n%s", k1)
	}
	b.args = []string{"bind", "-target=android", "./mobile"}
	if k3, _ := bindKey(repoRoot, nil, b); k3 == k1 {
		t.Error("a different target gave the same key")
	}
}
