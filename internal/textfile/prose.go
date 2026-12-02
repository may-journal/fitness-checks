package textfile

import (
	"regexp"
	"strings"
	"unicode"
)

// plainWord is a word as prose writes it: letters or a number, with quotes or brackets before and punctuation after.
var plainWord = regexp.MustCompile(`^[("'“‘\[]*(\p{L}[\p{L}\p{N}'’\-]*|\p{N}[\p{N}.,:]*)[)\]"'”’.,;:!?…%]*$`)

// minProseWords is the fewest plain words a line of prose holds.
const minProseWords = 3

// Prose reports text that reads as prose, as no line of code or data does.
// It holds three plain words or more, they are four in five of its tokens, and under half end in a comma.
func Prose(text string) bool {
	tokens, plain, commas := shape(text)
	return plain >= minProseWords && plain*5 >= tokens*4 && commas*2 < tokens
}

// wordy reports a line made of plain words, as a line of code or data is not.
func wordy(text string) bool {
	tokens, plain, _ := shape(text)
	return plain > 0 && plain*5 >= tokens*4
}

// proseMark is a lone mark prose sets between words, such as a dash, a bullet or an ampersand.
var proseMark = regexp.MustCompile(`^[-\x{2013}\x{2014}\x{2022}\x{00B7}&\/|#*>]+$`)

// shape counts the tokens of text other than prose marks, those that are plain words, and those ending in a comma.
func shape(text string) (tokens, plain, commas int) {
	for _, tok := range strings.Fields(text) {
		if proseMark.MatchString(tok) {
			continue
		}
		tokens++
		if plainWord.MatchString(tok) {
			plain++
		}
		if strings.HasSuffix(tok, ",") {
			commas++
		}
	}
	return tokens, plain, commas
}

// hasWordRune reports a token holding a letter or digit, which a lone mark such as a dash or bullet lacks.
func hasWordRune(tok string) bool {
	return strings.IndexFunc(tok, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}
