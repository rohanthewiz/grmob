// Not a session doc. The session docs are the *.md files beside this one, and
// the newest is the last of them by name (this file sorts after every dated
// one, so `ls | tail -1` lands here, not on a session).
//
// This directory is a module of its own for one reason: a directory holding a
// go.mod is left out of its parent module's zip, so every download of
// github.com/rohanthewiz/grmob skips the session record. At add25c5
// (2026-11-30) the record was 1.8 MB of an 8.78 MB zip (21.3%, 339 files), and
// it grows by a file per session. It stays in the repository and on GitHub;
// only the module download goes without it. Tags published before this file
// existed keep it in their zips: a published version never changes.
//
// The rest of ai_docs/ (the two skills, plans, the next list) stays in the
// module, so an agent reading the module cache still finds SKILL.md. That
// split was the owner's decision (N-143, D2).
//
// The other lever, `export-ignore` in .gitattributes, does not work here:
// cmd/go writes `* -export-subst -export-ignore` into the repository's
// attributes before it runs `git archive`, so the zip ignores both
// (cmd/go/internal/modfetch/codehost/git.go, ensureGitAttributes).
//
// There is no Go code here and never should be. internal/trackedfiles fails if
// this file goes away or stops declaring a module.
module github.com/rohanthewiz/grmob/ai_docs/claude_sessions

go 1.26.8
