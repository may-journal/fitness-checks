// cspell:ignore licen

// Package textfile is the one rule for which tracked files a prose check
// judges, and for the lines of copy each one holds.
package textfile

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"unicode/utf8"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
	"github.com/may-journal/fitness-runner/go/pkg/par"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// vendored names the folders that hold another project's files as copied in.
var vendored = []string{"node_modules", "vendor", "Pods", "Carthage", "third_party"}

// license matches a license text, which a repo copies as its author wrote it.
// The name may be in any case, with a suffix in capitals such as `-MIT` and a text extension.
const license = `(^|/)(?i:licen[sc]e|unlicense|copying|notice)([-.][A-Z0-9][A-Z0-9.-]*)?(\.(txt|md|rst))?$`

// Exclude is a prose check's Exclude pattern: vendored folders and license texts.
func Exclude() string {
	return match.Any(match.Dir(vendored...), license)
}

// excluded compiles Exclude once for the walk.
var excluded = regexp.MustCompile(Exclude())

// File is one tracked text file: its repo-relative path and its content.
type File struct {
	Rel  string
	Text string
}

// Markdown reports a Markdown file, which a check reads by its structure.
func (f File) Markdown() bool {
	return mdx.IsMarkdown(f.Rel)
}

// Code reports a source file whose comments the comments package reads.
func (f File) Code() bool {
	return comments.Lang(f.Rel, []byte(f.Text)) != ""
}

// IsText reports content that is text: valid UTF-8 that holds no NUL byte.
func IsText(data []byte) bool {
	return bytes.IndexByte(data, 0) < 0 && utf8.Valid(data)
}

// Paths lists the in-scope tracked files a prose check may judge, before any is read.
// It drops vendored folders, license texts, lockfiles, build wrappers and generated files.
func Paths(root string) []string {
	toolWritten := lang.IsToolWritten(langs.All)
	var kept []string
	for _, rel := range walkfs.InScope(walkfs.FilesByExt(root, "")) {
		if !excluded.MatchString(rel) && !toolWritten(rel) {
			kept = append(kept, rel)
		}
	}
	return walkfs.WithoutGenerated(root, kept)
}

// Scan runs judge over every text file among Paths, in path order.
// judge returns what it found and whether it judged the file, which counts it as checked.
func Scan(root string, judge func(File) (errs []string, judged bool)) checkkit.Result {
	return scan(root, nil, judge)
}

// ScanCopy is Scan for a judge that reads only a file's copy, as Lines gives it.
// A source file holds none, so one the runner shared a code view of is never opened.
func ScanCopy(root string, judge func(File) (errs []string, judged bool)) checkkit.Result {
	return scan(root, func([]byte) bool { return true }, judge)
}

// ScanCode is Scan for a judge that reads a file's copy and, in a source file, its code.
// codeFree reports a code view judge finds nothing in, so a source file with such a view is never opened.
func ScanCode(root string, codeFree func(view []byte) bool, judge func(File) (errs []string, judged bool)) checkkit.Result {
	return scan(root, codeFree, judge)
}

// scan runs judge over every text file among Paths, leaving out each source file with no copy whose view codeFree passes.
func scan(root string, codeFree func(view []byte) bool, judge func(File) ([]string, bool)) checkkit.Result {
	paths := Paths(root)
	results := par.Map(len(paths), 0, func(i int) scanned {
		if codeFree != nil && holdsNoCopy(root, paths[i], codeFree) {
			return scanned{}
		}
		return scanOne(root, paths[i], judge)
	})
	res := checkkit.Pass(0)
	for _, r := range results {
		if r.skipped != "" {
			res.Info = append(res.Info, r.skipped)
		}
		if r.judged {
			res.FilesChecked++
		}
		res.Errors = append(res.Errors, r.errs...)
	}
	res.Ok = len(res.Errors) == 0
	return res
}

// sourceLangs are the languages whose comments open with a slash or a hash.
// A file in one of them opens as JSON or markup only when its code does.
var sourceLangs = set("go", "swift", "typescript", "javascript", "java", "kotlin", "rust", "shell", "groovy")

// holdsNoCopy reports a source file that Lines gives no copy and whose code codeFree passes, told from the view the runner shared.
// The file itself is not opened.
func holdsNoCopy(root, rel string, codeFree func(view []byte) bool) bool {
	if os.Getenv(comments.ViewsEnv) == "" || !sourceLangs[comments.Lang(rel, nil)] {
		return false
	}
	view, err := comments.CodeFile(root, rel)
	return err == nil && !opensAsData(view) && codeFree(view)
}

// opensAsData reports a view whose first character past white space may open JSON or markup, which a parser reads.
// A character outside ASCII may be a byte order mark with either one after it.
func opensAsData(view []byte) bool {
	lead := bytes.TrimLeft(view, "\t\n\f\r ")
	return len(lead) > 0 && (lead[0] >= 0x80 || bytes.IndexByte([]byte("{[<"), lead[0]) >= 0)
}

// scanned is one file's outcome: its errors, whether it was judged, or why it could not be read.
type scanned struct {
	errs    []string
	judged  bool
	skipped string
}

// scanOne reads and judges one file, leaving out a file that is not text.
func scanOne(root, rel string, judge func(File) ([]string, bool)) scanned {
	data, err := read(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return scanned{skipped: walkfs.Unreadable(rel, err)}
	}
	data = asUTF8(data)
	if !IsText(data) {
		return scanned{}
	}
	errs, judged := judge(File{Rel: rel, Text: string(bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF")))})
	return scanned{errs: errs, judged: judged}
}

// probeBytes is how much of a file the NUL probe reads first.
const probeBytes = 8192

// read returns the file at name, stopping after probeBytes when they hold a NUL, so a large binary costs one small read.
// A UTF-16 file holds NUL bytes too, so its byte order mark lets the read go on.
func read(name string) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	probe := make([]byte, probeBytes)
	n, _ := io.ReadFull(f, probe)
	if utf16Order(probe[:n]) == nil && bytes.IndexByte(probe[:n], 0) >= 0 {
		return probe[:n], nil
	}
	rest, err := io.ReadAll(f)
	return append(probe[:n], rest...), err
}
