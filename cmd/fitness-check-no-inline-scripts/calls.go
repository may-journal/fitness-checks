// cspell:ignore nohup caffeinate

package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// afterCd is the folder the next call runs in after call, which may cd.
func afterCd(call shellCall, cwd string) string {
	words := call.words
	if len(words) != 2 || words[0].text != "cd" || !words[1].known {
		return cwd
	}
	if filepath.IsAbs(words[1].text) {
		return words[1].text
	}
	return filepath.Join(cwd, words[1].text)
}

// unwrap drops the assignments, shell keywords and wrappers, such as
// timeout and xargs, that lead the command a call runs.
func unwrap(words []shellWord) []shellWord {
	for len(words) > 0 {
		width := wrapperWidth(words)
		if width == 0 {
			return words
		}
		words = words[min(width, len(words)):]
	}
	return words
}

// assignment matches a leading NAME=value word.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// wrapperWidth is how many words lead the call before the command it runs,
// or 0 when the first word is that command.
func wrapperWidth(words []shellWord) int {
	word := words[0]
	if assignment.MatchString(word.text) {
		return 1
	}
	if !word.known {
		return 0
	}
	if slices.Contains(commandPrefixes, word.text) {
		return 1
	}
	if valued, ok := wrapperOptions[word.text]; ok {
		return 1 + optionsWidth(words[1:], valued.options) + valued.operands
	}
	return 0
}

// wrapper is a command that runs the command after its options and
// operands. It lists the options that take a value, and counts its operands.
type wrapper struct {
	options  []string
	operands int
}

// wrapperOptions are the wrappers by name; timeout reads a duration first.
var wrapperOptions = map[string]wrapper{
	"timeout":    {options: []string{"-s", "--signal", "-k", "--kill-after"}, operands: 1},
	"xargs":      {options: []string{"-I", "-n", "-P", "-L", "-d", "-E", "-s", "-a"}},
	"env":        {options: []string{"-u", "--unset", "-C", "--chdir", "-S"}},
	"sudo":       {options: []string{"-u", "-g", "-C", "-D", "-h", "-p", "-U", "-r", "-t"}},
	"time":       {options: []string{"-f", "-o"}},
	"nice":       {options: []string{"-n"}},
	"nohup":      {},
	"caffeinate": {options: []string{"-t", "-w"}},
}

// commandPrefixes are the shell keywords and wrappers that run the command
// after them with no value of their own.
var commandPrefixes = []string{"command", "exec", "do", "then", "else", "{", "!"}

// optionsWidth is how many words the leading options take. Each option in
// valued reads the next word as its value.
func optionsWidth(words []shellWord, valued []string) int {
	i := 0
	for i < len(words) && strings.HasPrefix(words[i].text, "-") {
		if slices.Contains(valued, words[i].text) {
			i++
		}
		i++
	}
	return i
}

// shellScript is the script a shell's -c call, such as `bash -c`, runs,
// when the shell knows it before it runs. The script is the first word
// after the options, once a short option cluster holds c.
func shellScript(words []shellWord) (string, bool) {
	if len(words) < 3 || !slices.Contains([]string{"bash", "sh", "zsh", "dash", "ksh", "fish"}, filepath.Base(words[0].text)) {
		return "", false
	}
	i := 1 + slices.IndexFunc(words[1:], func(w shellWord) bool { return !strings.HasPrefix(w.text, "-") })
	if i < 2 || !slices.ContainsFunc(words[1:i], commandFlag) {
		return "", false
	}
	return words[i].text, words[i].known
}

// commandFlag reports whether a word is a short option cluster holding c,
// such as -c or -lc.
func commandFlag(w shellWord) bool {
	return shortFlags.MatchString(w.text) && strings.Contains(w.text, "c")
}

// shortFlags matches a word of single-letter shell options, such as -lc.
var shortFlags = regexp.MustCompile(`^-[a-z]+$`)

// escapesRoot reports whether a path relative to the root leaves it.
func escapesRoot(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
