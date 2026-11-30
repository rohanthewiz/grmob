// Package trackedfiles holds checks about what this repository commits, as
// opposed to what its code does. It has no code of its own; its test reads
// the files git tracks.
//
// Two questions are asked of that listing. No tracked file is a compiled
// program (plan Part D, item 1). And the module zip, which is built from
// tracked files, leaves out the session record but keeps the skills (item 2,
// N-143): a go.mod in ai_docs/claude_sessions/ is what does it, and the test
// holds both halves.
//
// # Why a package of its own
//
// wasm/verify is where most repository-wide censuses live, but it registers
// every walk of the whole tree in a table against a budget (repowalks_test.go)
// and its shared walk skips files over 4 MiB and anything with a NUL byte in
// it. The binary check is about exactly those files, so it is not a question
// that walk can be asked, and its cost (one `git ls-files` and four bytes of
// each file) does not belong in that package's accounting. The zip check
// reads no file but one go.mod: it is a question about paths, which only
// git's listing answers, since the zip is built from the commit and not the
// working tree.
package trackedfiles
