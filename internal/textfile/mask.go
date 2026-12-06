package textfile

import (
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// MaskInline is mdx.MaskInline without its cost for text that holds nothing to mask.
// Each mask needs a code span, a link, an address or a version, so text with none comes back as it is.
func MaskInline(s string) string {
	if strings.IndexByte(s, '`') < 0 && !strings.Contains(s, "](") && !strings.Contains(s, "://") && !dottedDigits(s) {
		return s
	}
	return mdx.MaskInline(s)
}

// dottedDigits reports a period between two digits, which every version number holds.
func dottedDigits(s string) bool {
	for i := 1; i+1 < len(s); i++ {
		if s[i] == '.' && digit(s[i-1]) && digit(s[i+1]) {
			return true
		}
	}
	return false
}

// MayHold reports whether text may hold one of words, each given in lower case, in any case.
// Text outside ASCII always may, since a letter there can fold to an ASCII one.
func MayHold(text string, words ...string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] >= 0x80 {
			return true
		}
	}
	lower := strings.ToLower(text)
	for _, w := range words {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// digit reports an ASCII digit.
func digit(c byte) bool {
	return '0' <= c && c <= '9'
}

// letter reports an ASCII letter.
func letter(c byte) bool {
	return 'a' <= c|0x20 && c|0x20 <= 'z'
}

// plainASCII reports a token of ASCII letters and digits, with or without stops after them.
// It is a plain word and no prose mark, as the two patterns would find.
func plainASCII(tok string) bool {
	word := strings.TrimRight(tok, ".,;:!?")
	for i := 0; i < len(word); i++ {
		if !letter(word[i]) && !digit(word[i]) {
			return false
		}
	}
	return word != ""
}
