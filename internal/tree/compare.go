package tree

import (
	"strings"
	"unicode"
)

// Compare orders file names the way VS Code's explorer does: case-insensitive,
// numbers by value, punctuation before digits before letters, and lower case
// before upper case when names differ only in case.
func Compare(a, b string) int {
	if c := compareFolded(a, b); c != 0 {
		return c
	}
	return compareCase(a, b)
}

func compareFolded(a, b string) int {
	ar, br := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		if unicode.IsDigit(ar[i]) && unicode.IsDigit(br[j]) {
			ni, nj := digitsEnd(ar, i), digitsEnd(br, j)
			if c := compareNumbers(ar[i:ni], br[j:nj]); c != 0 {
				return c
			}
			i, j = ni, nj
			continue
		}
		if c := compareRunes(ar[i], br[j]); c != 0 {
			return c
		}
		i++
		j++
	}
	return (len(ar) - i) - (len(br) - j)
}

func compareCase(a, b string) int {
	ar, br := []rune(a), []rune(b)
	for i := range min(len(ar), len(br)) {
		if ar[i] == br[i] {
			continue
		}
		if unicode.IsLower(ar[i]) && unicode.IsUpper(br[i]) {
			return -1
		}
		if unicode.IsUpper(ar[i]) && unicode.IsLower(br[i]) {
			return 1
		}
		return int(ar[i]) - int(br[i])
	}
	return len(ar) - len(br)
}

func digitsEnd(r []rune, i int) int {
	for i < len(r) && unicode.IsDigit(r[i]) {
		i++
	}
	return i
}

func compareNumbers(a, b []rune) int {
	a, b = trimZeros(a), trimZeros(b)
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(string(a), string(b))
}

func trimZeros(r []rune) []rune {
	for len(r) > 1 && r[0] == '0' {
		r = r[1:]
	}
	return r
}

// _punctuation lists punctuation in the Unicode collation order that VS Code's
// Intl.Collator uses.
const _punctuation = "_-,;:!?.'\"()[]{}@*/\\&#%`^+<=>|~$"

func compareRunes(a, b rune) int {
	if a == b {
		return 0
	}
	ka, kb := class(a), class(b)
	if ka != kb {
		return ka - kb
	}
	if ka == 0 {
		ia, ib := strings.IndexRune(_punctuation, a), strings.IndexRune(_punctuation, b)
		if ia >= 0 && ib >= 0 {
			return ia - ib
		}
	}
	return int(a) - int(b)
}

func class(r rune) int {
	switch {
	case unicode.IsLetter(r):
		return 2
	case unicode.IsDigit(r):
		return 1
	default:
		return 0
	}
}
