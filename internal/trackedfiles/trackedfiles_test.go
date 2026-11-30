package trackedfiles

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// executableMagics are the first bytes of a compiled native program, the
// formats `go build` writes on the platforms this repository is built on.
//
// Mach-O is listed in both byte orders and both word sizes. The fat
// (universal) header, CA FE BA BE, is left out on purpose: a Java .class file
// begins with the same four bytes, and the Android shell is a Gradle project.
// A universal binary is not what `go build` makes, so leaving it out costs
// nothing this check exists for.
var executableMagics = []struct {
	name  string
	magic []byte
}{
	{"ELF", []byte{0x7f, 'E', 'L', 'F'}},
	{"Mach-O 32-bit", []byte{0xfe, 0xed, 0xfa, 0xce}},
	{"Mach-O 64-bit", []byte{0xfe, 0xed, 0xfa, 0xcf}},
	{"Mach-O 32-bit, little-endian", []byte{0xce, 0xfa, 0xed, 0xfe}},
	{"Mach-O 64-bit, little-endian", []byte{0xcf, 0xfa, 0xed, 0xfe}},
	{"PE (Windows)", []byte{'M', 'Z'}},
}

// executableKind names the format whose magic head begins with, or "".
func executableKind(head []byte) string {
	for _, m := range executableMagics {
		if bytes.HasPrefix(head, m.magic) {
			return m.name
		}
	}
	return ""
}

// No compiled program is tracked (plan Part D, item 1).
//
// Two were: `chat` at the root, a 3.9 MB Mach-O that `go build
// ./examples/chat` leaves in the working directory, and cmd/docs/docs, the
// 9.6 MB docs server `go build` leaves beside its source. Between them they
// were a fifth of every module download and in every clone, and nothing
// read them (the docs image builds its server from source). A build product
// has no business in the history, and a binary is the one kind of file no
// review reads, so this holds the line by content rather than by name: a
// binary under any name, anywhere in the tree, fails here.
func TestNoTrackedFileIsACompiledProgram(t *testing.T) {
	root, tracked := trackedPaths(t)

	var found []string
	checked := 0
	for _, rel := range tracked {
		f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			// An index entry with no file on disk (deleted, unstaged; a sparse
			// checkout): there is nothing here to read.
			continue
		}
		head := make([]byte, 4)
		n, _ := io.ReadFull(f, head)
		f.Close()
		checked++
		if kind := executableKind(head[:n]); kind != "" {
			found = append(found, rel+" ("+kind+")")
		}
	}
	if checked == 0 {
		t.Fatal("git listed no readable files, so this check checked nothing")
	}
	if len(found) > 0 {
		t.Fatalf("%d tracked file(s) are compiled programs:\n  %s\n\n"+
			"A build product does not belong in the history. Untrack it with "+
			"`git rm --cached <path>`, and add the path to .gitignore so the "+
			"next build does not bring it back.",
			len(found), strings.Join(found, "\n  "))
	}
}

// The magics match the formats they claim to, and a file that only starts
// like one does not slip through on its extension. These are the heads of
// the two files the check was written for, and of files that are allowed.
func TestTheMagicsTellAProgramFromAFile(t *testing.T) {
	for _, tc := range []struct {
		head []byte
		want string
	}{
		{[]byte{0xcf, 0xfa, 0xed, 0xfe}, "Mach-O 64-bit, little-endian"}, // chat, cmd/docs/docs (arm64)
		{[]byte{0x7f, 'E', 'L', 'F'}, "ELF"},                             // the same build on Linux CI
		{[]byte{'P', 'K', 0x03, 0x04}, ""},                               // gradle-wrapper.jar, a zip
		{[]byte{0xca, 0xfe, 0xba, 0xbe}, ""},                             // a Java class file
		{[]byte{0x00, 'a', 's', 'm'}, ""},                                // a wasm module (wasm/main.wasm is ignored, but allowed)
		{[]byte{0x89, 'P', 'N', 'G'}, ""},                                // the screenshots under docs/
		{[]byte("pack"), ""},
		{nil, ""}, // an empty file
	} {
		if got := executableKind(tc.head); got != tc.want {
			t.Errorf("executableKind(% x) = %q, want %q", tc.head, got, tc.want)
		}
	}
}

// trackedPaths returns the repository root and every path git tracks in it,
// slash-separated and relative to that root. It skips the test when there is
// no git or no checkout: every check here is a question about what git
// tracks, and without a listing there is no answer to give.
func trackedPaths(t *testing.T) (root string, paths []string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on PATH: this check is a question about what git tracks")
	}
	// -z: paths as git stores them, NUL-separated, never quoted.
	out, err := exec.Command("git", "-C", root, "ls-files", "--cached", "-z").Output()
	if err != nil {
		t.Skipf("git could not list this tree (%v): not a checkout, nothing tracked to check", err)
	}
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel != "" {
			paths = append(paths, rel)
		}
	}
	return root, paths
}

// nestedModule returns the directory of the innermost tracked go.mod that
// sits strictly between the repository root and rel, or "" when the root
// module is rel's module.
//
// It answers the question the module zip asks. golang.org/x/mod/zip, which
// both the go command and the proxy build zips with, leaves out every file in
// a directory that holds a go.mod, and in every directory below it: that file
// belongs to another module. The zip is built from the commit, not the
// working tree, so only a TRACKED go.mod counts, and that is what goMods
// holds.
//
//	go.mod                          root module
//	ai_docs/SKILL.md                → ""                         (in the zip)
//	ai_docs/claude_sessions/go.mod  nested module
//	ai_docs/claude_sessions/x.md    → "ai_docs/claude_sessions"  (left out)
func nestedModule(goMods map[string]bool, rel string) string {
	// Walk up from rel's own directory, so the innermost go.mod wins. The root
	// ("." from path.Dir) is the module being zipped, so it ends the walk
	// without counting.
	for dir := pathDir(rel); dir != "."; dir = pathDir(dir) {
		if goMods[dir] {
			return dir
		}
	}
	return ""
}

// pathDir is path.Dir for git's slash-separated paths, spelled out so that
// this file need not import both path and path/filepath and risk the wrong
// one on Windows.
func pathDir(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return "."
}

// The session record is left out of every module download, and the skills
// are not (N-143, plan Part D, item 2).
//
// ai_docs/claude_sessions/ was a fifth of the module zip and grows by a file
// per session, and no consumer of the framework reads it. A go.mod in that
// directory takes it out of the zip without taking it out of the
// repository. The owner chose sessions only: the two skills (and the plans
// and next list beside them) stay in the module, so an agent that reads the
// module cache still finds them. Both halves of that choice are held here. A
// go.mod moved up to ai_docs/ would shrink the zip a little more and fail the
// second half, which is the point: that is a different decision.
func TestSessionDocsStayOutOfTheModuleZipAndTheSkillsStayIn(t *testing.T) {
	const sessions = "ai_docs/claude_sessions"
	root, tracked := trackedPaths(t)

	goMods := map[string]bool{}
	for _, rel := range tracked {
		if rel == "go.mod" || strings.HasSuffix(rel, "/go.mod") {
			goMods[pathDir(rel)] = true
		}
	}

	// The go.mod is there and still declares a module. A go.mod with no
	// module line would make `go build ./...` from the root fail inside this
	// directory, so the zip rule alone is not the whole check.
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(sessions+"/go.mod")))
	switch {
	case !goMods[sessions]:
		t.Fatalf("%s/go.mod is not tracked, so every session doc is back in the module zip", sessions)
	case err != nil:
		t.Fatalf("%s/go.mod is tracked but unreadable: %v", sessions, err)
	case !strings.Contains(string(src), "\nmodule github.com/rohanthewiz/grmob/"+sessions+"\n"):
		t.Fatalf("%s/go.mod does not declare module github.com/rohanthewiz/grmob/%s", sessions, sessions)
	}

	var inZip, goFiles []string
	docs := 0
	for _, rel := range tracked {
		if !strings.HasPrefix(rel, sessions+"/") {
			continue
		}
		if strings.HasSuffix(rel, ".md") {
			docs++
		}
		// A Go file here would be a package in a module nothing builds,
		// vets or tests.
		if strings.HasSuffix(rel, ".go") {
			goFiles = append(goFiles, rel)
		}
		// A deeper go.mod would still keep the file out, so the question is
		// only whether ANY nested module claims it.
		if nestedModule(goMods, rel) == "" {
			inZip = append(inZip, rel)
		}
	}
	if docs == 0 {
		t.Fatalf("git tracks no session docs under %s/, so this check checked nothing", sessions)
	}
	if len(inZip) > 0 {
		t.Errorf("%d session file(s) would be in the module zip:\n  %s", len(inZip), strings.Join(inZip, "\n  "))
	}
	if len(goFiles) > 0 {
		t.Errorf("Go source under %s/, which is a module only to stay out of the zip:\n  %s",
			sessions, strings.Join(goFiles, "\n  "))
	}

	for _, skill := range []string{"ai_docs/SKILL.md", "ai_docs/SKILL-component.md"} {
		if mod := nestedModule(goMods, skill); mod != "" {
			t.Errorf("%s is left out of the module zip by %s/go.mod. The skills were "+
				"kept in the module on purpose; only the session record was taken out.", skill, mod)
		}
	}
}

// nestedModule matches the zip rule on the shapes this repository has, and
// on the ones a mistake would produce.
func TestNestedModuleFollowsTheZipRule(t *testing.T) {
	goMods := map[string]bool{".": true, "cmd/docs": true, "ai_docs/claude_sessions": true}
	for _, tc := range []struct{ rel, want string }{
		{"go.mod", ""},
		{"core/node.go", ""},
		{"ai_docs/SKILL.md", ""},
		{"ai_docs/plans/non_goals.md", ""},
		{"ai_docs/claude_sessions/go.mod", "ai_docs/claude_sessions"},
		{"ai_docs/claude_sessions/2026-1130-0000-x.md", "ai_docs/claude_sessions"},
		{"ai_docs/claude_sessions/deeper/x.md", "ai_docs/claude_sessions"},
		{"cmd/docs/main.go", "cmd/docs"},
		{"cmd/grmob/main.go", ""},
		{"cmd/docs-other/x.go", ""}, // a shared prefix is not a parent
	} {
		if got := nestedModule(goMods, tc.rel); got != tc.want {
			t.Errorf("nestedModule(%q) = %q, want %q", tc.rel, got, tc.want)
		}
	}
}
