package main

import (
	"bytes"
	"fmt"
	"strings"
)

// unifiedDiff returns the unified diff (three lines of context) turning a into
// b, headed by the two names, or "" when they are equal. It is what `grmob
// upgrade -diff` prints for each shell file.
//
// # Why its own diff
//
// cmd/grmob imports only the standard library, so that registering it as a
// tool adds nothing to an app's module graph (plan C3), and the standard
// library's diff is internal. Shelling out to diff(1) or git would make the
// output depend on what the machine has. The files compared are a shell's
// sources and build files — hundreds of lines, rarely a few thousand — so a
// plain longest-common-subsequence table is fast enough:
//
//	a: [ common prefix | a middle | common suffix ]
//	b: [ common prefix | b middle | common suffix ]
//	                     └── LCS table, len(a mid) × len(b mid) cells
//
// Trimming the prefix and suffix first is what keeps the table small: an
// upgrade usually changes a few lines in one place. Past maxDiffCells the
// diff gives up and says how many lines each side has, rather than allocate
// hundreds of megabytes for a file nobody would read as a diff anyway.
func unifiedDiff(aName, bName string, a, b []byte) string {
	if bytes.Equal(a, b) {
		return ""
	}
	header := fmt.Sprintf("--- %s\n+++ %s\n", aName, bName)
	if bytes.IndexByte(a, 0) >= 0 || bytes.IndexByte(b, 0) >= 0 {
		return header + "Binary files differ\n"
	}
	al, bl := splitLines(a), splitLines(b)
	ops, ok := diffLines(al, bl)
	if !ok {
		return header + fmt.Sprintf("(too different to show: %d lines before, %d after)\n", len(al), len(bl))
	}
	return header + formatHunks(ops, al, bl)
}

// maxDiffCells bounds the LCS table: 4M cells of int32 is 16 MB.
const maxDiffCells = 4 << 20

// splitLines splits on "\n", keeping a final line that has no newline. A
// missing newline at the end is not marked the way diff(1) marks it; for a
// human reading an upgrade, the content of the line is what matters.
func splitLines(b []byte) []string {
	s := string(b)
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// diffOp is one line of the edit script: kept (' '), deleted ('-') or
// inserted ('+'), with its index into a (for ' ' and '-') or b ('+').
type diffOp struct {
	kind byte
	a, b int
}

// diffLines computes an edit script from a to b. ok is false when the
// changed middle is too large for the table.
func diffLines(a, b []string) (ops []diffOp, ok bool) {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	am, bm := a[pre:len(a)-suf], b[pre:len(b)-suf]
	n, m := len(am), len(bm)
	if (n+1)*(m+1) > maxDiffCells {
		return nil, false
	}

	for i := 0; i < pre; i++ {
		ops = append(ops, diffOp{' ', i, i})
	}
	// lcs[i*(m+1)+j] is the length of the longest common subsequence of
	// am[i:] and bm[j:], filled from the end so the walk below can go forward.
	lcs := make([]int32, (n+1)*(m+1))
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if am[i] == bm[j] {
				lcs[i*(m+1)+j] = lcs[(i+1)*(m+1)+j+1] + 1
			} else {
				lcs[i*(m+1)+j] = max(lcs[(i+1)*(m+1)+j], lcs[i*(m+1)+j+1])
			}
		}
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && am[i] == bm[j]:
			ops = append(ops, diffOp{' ', pre + i, pre + j})
			i++
			j++
		// Deletions before insertions where both are optimal, which is the
		// order readers expect: the old line, then its replacement.
		case j == m || (i < n && lcs[(i+1)*(m+1)+j] >= lcs[i*(m+1)+j+1]):
			ops = append(ops, diffOp{'-', pre + i, -1})
			i++
		default:
			ops = append(ops, diffOp{'+', -1, pre + j})
			j++
		}
	}
	for k := 0; k < suf; k++ {
		ops = append(ops, diffOp{' ', len(a) - suf + k, len(b) - suf + k})
	}
	return ops, true
}

// diffContext is how many unchanged lines frame a change.
const diffContext = 3

// formatHunks groups an edit script into "@@ -l,s +l,s @@" hunks. Two changes
// closer than twice the context share a hunk, as in diff -u.
func formatHunks(ops []diffOp, a, b []string) string {
	// apos[k] and bpos[k] are how many lines of a and b precede ops[k]; they
	// give each hunk its starting line numbers.
	apos, bpos := make([]int, len(ops)+1), make([]int, len(ops)+1)
	for k, op := range ops {
		apos[k+1], bpos[k+1] = apos[k], bpos[k]
		if op.kind != '+' {
			apos[k+1]++
		}
		if op.kind != '-' {
			bpos[k+1]++
		}
	}

	var out strings.Builder
	k := 0
	for k < len(ops) {
		for k < len(ops) && ops[k].kind == ' ' {
			k++
		}
		if k == len(ops) {
			break
		}
		start := max(0, k-diffContext)
		end := k
		for {
			for end < len(ops) && ops[end].kind != ' ' {
				end++
			}
			run := end
			for run < len(ops) && ops[run].kind == ' ' {
				run++
			}
			if run < len(ops) && run-end <= 2*diffContext {
				end = run // the next change is close: keep going in this hunk
				continue
			}
			end = min(len(ops), end+diffContext)
			break
		}

		aCount, bCount := apos[end]-apos[start], bpos[end]-bpos[start]
		// diff -u numbers an empty side by the line before it.
		aStart, bStart := apos[start]+1, bpos[start]+1
		if aCount == 0 {
			aStart--
		}
		if bCount == 0 {
			bStart--
		}
		fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", aStart, aCount, bStart, bCount)
		for _, op := range ops[start:end] {
			var line string
			if op.kind == '+' {
				line = b[op.b]
			} else {
				line = a[op.a]
			}
			out.WriteByte(op.kind)
			out.WriteString(line)
			out.WriteByte('\n')
		}
		k = end
	}
	return out.String()
}
