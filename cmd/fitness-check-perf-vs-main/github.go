package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// marker ends the sticky pull request comment, so the next run edits it.
const marker = checkkit.MarkerPrefix + "perf-vs-main -->"

// publish shows text on GitHub when it runs under Actions: in the step
// summary and, on a pull request, as one sticky comment. It returns a note
// for each place GitHub refused, which never fails the check.
func publish(text string) []string {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		return nil
	}
	return nonEmpty([]string{summarize(text), comment(text)})
}

// summarize appends text to the step summary, or returns why it could not.
func summarize(text string) string {
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return ""
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = f.WriteString(text + "\n")
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		return "could not write the step summary: " + err.Error()
	}
	return ""
}

// comment posts text as the pull request's sticky comment, or returns why
// it could not.
func comment(text string) string {
	number, repo := pullNumber(), os.Getenv("GITHUB_REPOSITORY")
	if number == 0 || repo == "" {
		return ""
	}
	if err := postSticky(repo, number, text+"\n\n"+marker); err != nil {
		return "could not post the median table on the pull request: " + err.Error()
	}
	return ""
}

// pullNumber is the pull request number of a pull_request event, or 0.
func pullNumber() int {
	if !strings.HasPrefix(os.Getenv("GITHUB_EVENT_NAME"), "pull_request") {
		return 0
	}
	var ev struct {
		Number int `json:"number"`
		PR     struct {
			Number int `json:"number"`
		} `json:"pull_request"`
	}
	raw, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil || json.Unmarshal(raw, &ev) != nil {
		return 0
	}
	return cmp.Or(ev.PR.Number, ev.Number)
}

// postSticky edits the bot comment that ends in the marker, or posts one.
// A person who quotes the table owns a comment the bot cannot edit.
func postSticky(repo string, number int, body string) error {
	comments := fmt.Sprintf("repos/%s/issues/%d/comments", repo, number)
	ids, err := gh(nil, "api", "--paginate", comments, "--jq", `.[] | select(.user.type == "Bot" and (.body | endswith("`+marker+`"))) | .id`)
	if err != nil {
		return err
	}
	var payload bytes.Buffer
	enc := json.NewEncoder(&payload)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]string{"body": body}); err != nil {
		return err
	}
	if id, _, _ := strings.Cut(strings.TrimSpace(ids), "\n"); id != "" {
		_, err = gh(&payload, "api", "-X", "PATCH", fmt.Sprintf("repos/%s/issues/comments/%s", repo, id), "--input", "-")
		return err
	}
	_, err = gh(&payload, "api", "-X", "POST", comments, "--input", "-")
	return err
}

// gh runs gh with args and stdin, returning its output or an error that
// carries what it printed to stderr.
func gh(stdin *bytes.Buffer, args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gh %s: %w: %s", strings.Join(args[:2], " "), err, strings.TrimSpace(errs.String()))
	}
	return out.String(), nil
}
