package utils

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"
)

// Hash returns a stable hexadecimal FNV-1a 64-bit hash for s.
// The same input always produces the same identifier string.
func Hash(s string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s)) // Write never returns error for fnv
	return fmt.Sprintf("%x", h.Sum64())
}

// EscapeControlChars shows control characters escaped, e.g. a newline as \n.
// git -z and jj print file names raw, so a name could otherwise span several
// rows or send terminal escape sequences.
func EscapeControlChars(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			quoted := strconv.QuoteRune(r)
			b.WriteString(quoted[1 : len(quoted)-1])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
