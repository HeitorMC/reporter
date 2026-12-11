package store

import (
	"slices"
	"strings"
)

// contextLines is how many unchanged lines the diff shows around a change.
const contextLines = 2

type diffOp struct {
	mark byte // ' ', '-' or '+'
	line string
}

// lineDiff shows the changed lines of before and after as "- " and "+ ",
// with contextLines unchanged lines around them and "..." for the gaps.
func lineDiff(before, after []byte) string {
	ops := diffOps(splitLines(before), splitLines(after))
	keep := nearChanges(ops)
	var b strings.Builder
	skipped := false
	for i, op := range ops {
		if !keep[i] {
			skipped = true
			continue
		}
		if skipped && b.Len() > 0 {
			b.WriteString("  ...\n")
		}
		skipped = false
		b.WriteString(string(op.mark) + " " + op.line + "\n")
	}
	return b.String()
}

func splitLines(data []byte) []string {
	text := strings.TrimSuffix(string(data), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// diffOps walks a longest-common-subsequence table. The files are small, so
// the quadratic table is fine.
func diffOps(a, b []string) []diffOp {
	lcs := lcsTable(a, b)
	var ops []diffOp
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			ops, i, j = append(ops, diffOp{' ', a[i]}), i+1, j+1
		case i < len(a) && (j == len(b) || lcs[i+1][j] >= lcs[i][j+1]):
			ops, i = append(ops, diffOp{'-', a[i]}), i+1
		default:
			ops, j = append(ops, diffOp{'+', b[j]}), j+1
		}
	}
	return ops
}

func lcsTable(a, b []string) [][]int {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i, v := range slices.Backward(a) {
		for j := len(b) - 1; j >= 0; j-- {
			lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			if v == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			}
		}
	}
	return lcs
}

func nearChanges(ops []diffOp) []bool {
	keep := make([]bool, len(ops))
	for i, op := range ops {
		if op.mark == ' ' {
			continue
		}
		for k := max(0, i-contextLines); k <= min(len(ops)-1, i+contextLines); k++ {
			keep[k] = true
		}
	}
	return keep
}
