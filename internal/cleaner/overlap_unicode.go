package cleaner

import (
	"slices"
	"unicode/utf8"
)

// Two strings have equal NFC forms iff their NFD forms are equal. Use NFD
// for comparison only, avoiding a second table for canonical composition.
// Never rewrite the path used for filesystem operations.
func canonicalDecomposition(path string) string {
	for i := 0; i < len(path); i++ {
		if path[i] >= utf8.RuneSelf {
			return decomposePath(path)
		}
	}
	return path
}

func decomposePath(path string) string {
	var out []rune
	for _, r := range path {
		switch {
		case r >= 0xac00 && r <= 0xd7a3:
			// Unicode Hangul decomposition: 21 vowels, 28 trailing forms.
			index := r - 0xac00
			out = append(out, 0x1100+index/(21*28), 0x1161+index/28%21)
			if tail := index % 28; tail != 0 {
				out = append(out, 0x11a7+tail)
			}
		case pathDecomposition[r] != "":
			out = append(out, []rune(pathDecomposition[r])...)
		default:
			out = append(out, r)
		}
	}
	// Canonical order is stable within each run of non-starters.
	for i := 0; i < len(out); {
		if pathCombiningClass[out[i]] == 0 {
			i++
			continue
		}
		start := i
		for i < len(out) && pathCombiningClass[out[i]] != 0 {
			i++
		}
		slices.SortStableFunc(out[start:i], func(a, b rune) int {
			return int(pathCombiningClass[a]) - int(pathCombiningClass[b])
		})
	}
	return string(out)
}
