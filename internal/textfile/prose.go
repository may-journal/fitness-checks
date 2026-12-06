package textfile

import (
	"regexp"
	"strings"
	"unicode"
)

// plainWord is a word as prose writes it, with quotes or brackets before and punctuation after.
// Marks inside it join its parts, as in `e.g.`, `24/7`, `$4.99` and `well-kept`.
var plainWord = regexp.MustCompile(`^[("'“‘\[]*[$€£]?[\p{L}\p{N}]+(?:[.,:'’/&\x{2013}\x{2014}-][\p{L}\p{N}]+)*[)\]"'”’.,;:!?…%]*$`)

// minProseWords is the fewest plain words a line of prose holds.
const minProseWords = 3

// Prose reports text that reads as prose, as no line of code or data does.
// It holds three plain words or more, they are four in five of its tokens, and under half end in a comma.
func Prose(text string) bool {
	tokens, plain, commas := shape(text)
	return plain >= minProseWords && plain*5 >= tokens*4 && commas*2 < tokens
}

// Worded reports text that holds a plain word, which a path or a row of symbols lacks.
func Worded(text string) bool {
	_, plain, _ := shape(text)
	return plain > 0
}

// Wordy reports a line made of plain words, as a line of code or data is not.
func Wordy(text string) bool {
	tokens, plain, _ := shape(text)
	return plain > 0 && plain*5 >= tokens*4
}

// proseMark is a lone mark prose sets between words: a dash, a bullet, an ampersand or a symbol such as an emoji.
var proseMark = regexp.MustCompile(`^(?:[^\x00-\x7F\p{L}\p{N}]|[-&/|#*>])+$`)

// shape counts the tokens of text other than prose marks, those that are plain words, and those ending in a comma.
func shape(text string) (tokens, plain, commas int) {
	for _, tok := range strings.Fields(text) {
		word, mark := kind(tok)
		if mark {
			continue
		}
		tokens++
		if word {
			plain++
		}
		if strings.HasSuffix(tok, ",") {
			commas++
		}
	}
	return tokens, plain, commas
}

// kind reports whether tok is a plain word or a prose mark, trying the patterns only on a token plainASCII cannot tell.
func kind(tok string) (word, mark bool) {
	if plainASCII(tok) {
		return true, false
	}
	if proseMark.MatchString(tok) {
		return false, true
	}
	return plainWord.MatchString(tok), false
}

// hasWordRune reports a token holding a letter or digit, which a lone mark such as a dash or bullet lacks.
func hasWordRune(tok string) bool {
	return strings.IndexFunc(tok, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}
