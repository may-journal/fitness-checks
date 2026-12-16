package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// github asks GitHub's GraphQL API every call's question in one request.
type github struct {
	ctx      context.Context
	endpoint string
}

// newGitHub is a github whose request ends with ctx.
func newGitHub(ctx context.Context) *github {
	return &github{ctx: ctx, endpoint: graphqlURL()}
}

// graphqlURL is GITHUB_GRAPHQL_URL, which GitHub jobs set, else the endpoint
// beside GITHUB_API_URL, as GitHub Enterprise Server serves `/api/graphql`.
func graphqlURL() string {
	if url := os.Getenv("GITHUB_GRAPHQL_URL"); url != "" {
		return url
	}
	root := strings.TrimRight(os.Getenv("GITHUB_API_URL"), "/")
	if root == "" {
		return "https://api.github.com/graphql"
	}
	return strings.TrimSuffix(root, "/v3") + "/graphql"
}

// maxAnswer bounds the bytes read from GitHub's answer.
const maxAnswer = 8 << 20

// judgeAll judges the distinct calls from one GraphQL answer, in call order.
func (g *github) judgeAll(calls []call) []outcome {
	out := make([]outcome, len(calls))
	repos, q := query(calls)
	a, err := g.ask(q)
	var refused refusal
	for i, c := range calls {
		switch {
		case errors.As(err, &refused):
			out[i] = outcome{verdict: verdict{note: "skipped, GitHub answered " + string(refused)}}
		case err != nil:
			out[i] = outcome{err: err}
		default:
			v, err := a.judge(c, repos[c.repo], i)
			out[i] = outcome{verdict: v, err: err}
		}
	}
	return out
}

// query is one GraphQL query with each repo's alias. Per repo it asks each
// call's tag, branch, commit and path, under aliases such as t0 and p0.
func query(calls []call) (map[string]string, string) {
	aliases := map[string]string{}
	var order []string
	fields := map[string]*strings.Builder{}
	for i, c := range calls {
		b := fields[c.repo]
		if b == nil {
			aliases[c.repo] = fmt.Sprintf("r%d", len(order))
			order = append(order, c.repo)
			b = &strings.Builder{}
			fields[c.repo] = b
		}
		if shaRe.MatchString(c.ref) {
			fmt.Fprintf(b, "c%d: object(expression: %s) { __typename }\n", i, quote(c.ref))
		} else {
			fmt.Fprintf(b, "t%d: ref(qualifiedName: %s) { name }\n", i, quote("refs/tags/"+c.ref))
			fmt.Fprintf(b, "h%d: ref(qualifiedName: %s) { name }\n", i, quote("refs/heads/"+c.ref))
		}
		fmt.Fprintf(b, "p%d: object(expression: %s) { __typename ... on Tree { entries { name } } }\n", i, quote(c.ref+":"+c.dir))
	}
	var q strings.Builder
	q.WriteString("query {\n")
	for _, repo := range order {
		owner, name, _ := strings.Cut(repo, "/")
		fmt.Fprintf(&q, "%s: repository(owner: %s, name: %s) {\n%s}\n", aliases[repo], quote(owner), quote(name), fields[repo])
	}
	q.WriteString("}\n")
	return aliases, q.String()
}

// quote is s as a GraphQL string literal, whose escapes JSON's match.
func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// answer is GitHub's GraphQL answer: each repository field's fields, null
// when GitHub refused it, and the errors it gave.
type answer struct {
	Data    map[string]map[string]*object `json:"data"`
	Errors  []gqlError                    `json:"errors"`
	Message string                        `json:"message"`
}

// object is one ref or object field: a tree lists its entries.
type object struct {
	Typename string  `json:"__typename"`
	Entries  []entry `json:"entries"`
}

// entry is one name a tree lists.
type entry struct {
	Name string `json:"name"`
}

// gqlError is one GraphQL error, at the field path it names.
type gqlError struct {
	Type    string `json:"type"`
	Path    []any  `json:"path"`
	Message string `json:"message"`
}

// refusal is a GitHub answer that leaves calls without a verdict.
type refusal string

func (r refusal) Error() string { return string(r) }

// ask posts q once. It returns the answer, a refusal of the request, or
// an environment error such as no network or a spent rate limit.
func (g *github) ask(q string) (answer, error) {
	token, err := githubToken(g.ctx)
	if err != nil {
		return answer{}, err
	}
	body, _ := json.Marshal(map[string]string{"query": q})
	req, err := http.NewRequestWithContext(g.ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return answer{}, checkkit.Internal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return answer{}, checkkit.Internal(fmt.Errorf("GitHub GraphQL: %w", err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return answer{}, checkkit.Internal(fmt.Errorf("GitHub GraphQL: %w", err))
	}
	return judgeAnswer(resp, raw)
}

// judgeAnswer decodes GitHub's answer, or says why it holds no data.
func judgeAnswer(resp *http.Response, raw []byte) (answer, error) {
	var a answer
	decodeErr := json.Unmarshal(raw, &a)
	if err := statusErr(resp, a); err != nil {
		return a, err
	}
	if decodeErr != nil {
		return a, checkkit.Internal(fmt.Errorf("GitHub GraphQL answered no JSON: %w", decodeErr))
	}
	if a.Data == nil {
		return a, checkkit.Internal(fmt.Errorf("GitHub GraphQL answered no data: %s", firstError(a)))
	}
	return a, nil
}

// statusErr is the error of a spent rate limit or rejected token. Any other
// status but 200 refuses every call, and 200 gives nil.
func statusErr(resp *http.Response, a answer) error {
	said := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, firstLine(a.Message, errors.New(http.StatusText(resp.StatusCode))))
	switch {
	case resp.StatusCode == http.StatusUnauthorized || rateLimited(resp, a):
		return checkkit.Internal(fmt.Errorf("GitHub GraphQL: %s", firstLine(limitMessage(a), errors.New(said))))
	case resp.StatusCode != http.StatusOK:
		return refusal(said)
	}
	return nil
}

// rateLimited reports whether GitHub refused the request for a spent rate limit.
func rateLimited(resp *http.Response, a answer) bool {
	spent := resp.StatusCode != http.StatusOK && resp.Header.Get("X-RateLimit-Remaining") == "0"
	return spent || limitMessage(a) != "" || strings.Contains(strings.ToLower(a.Message), "rate limit")
}

// firstError is the first GraphQL error message, or a note that there is none.
func firstError(a answer) string {
	if len(a.Errors) == 0 {
		return "no error given"
	}
	return a.Errors[0].Message
}

// limitMessage is the message of a RATE_LIMITED error, or empty.
func limitMessage(a answer) string {
	for _, e := range a.Errors {
		if e.Type == "RATE_LIMITED" {
			return e.Message
		}
	}
	return ""
}

// githubToken is GH_TOKEN, else GITHUB_TOKEN, else what one `gh auth token` prints.
func githubToken(ctx context.Context) (string, error) {
	for _, name := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token, nil
		}
	}
	o := checkkit.Exec(exec.CommandContext(ctx, "gh", "auth", "token"))
	token := strings.TrimSpace(o.Stdout)
	if err := checkkit.GHErr(ctx, o); err != nil || token == "" {
		return "", checkkit.Internal(fmt.Errorf("no GitHub token: GH_TOKEN and GITHUB_TOKEN are unset and gh auth token answered %s", firstLine(o.Stderr, err)))
	}
	return token, nil
}

// firstLine is the first line of a tool's error output, or the run error.
func firstLine(stderr string, err error) string {
	if line, _, _ := strings.Cut(strings.TrimSpace(stderr), "\n"); line != "" {
		return line
	}
	return fmt.Sprint(err)
}

// judge is call i's verdict from the fields of the repo under alias, or
// from the error GitHub gave there.
func (a answer) judge(c call, alias string, i int) (verdict, error) {
	if e, ok := a.errorAt(alias, i); ok {
		return e.verdict(c)
	}
	if a.Data[alias] == nil {
		return verdict{}, fmt.Errorf("GitHub GraphQL gave no answer on %s", c.repo)
	}
	field := func(kind string) *object { return a.Data[alias][fmt.Sprintf("%s%d", kind, i)] }
	if shaRe.MatchString(c.ref) {
		return shaVerdict(c, field("c"), field("p")), nil
	}
	return tagVerdict(c, field("t"), field("h"), field("p")), nil
}

// tagVerdict judges a ref that is no full sha. A tag must hold the path, a
// branch is out of scope, and any other ref fails.
func tagVerdict(c call, tag, branch, at *object) verdict {
	switch {
	case tag != nil:
		return pathVerdict(c, at)
	case branch != nil:
		return verdict{}
	}
	return verdict{finding: fmt.Sprintf("%s is not a tag, a branch, or a full commit sha", c.ref)}
}

// shaVerdict judges a full sha: it must name a commit holding the path.
func shaVerdict(c call, commit, at *object) verdict {
	if commit == nil && !pathExists(c, at) {
		return verdict{finding: fmt.Sprintf("no commit %s exists", c.ref)}
	}
	return pathVerdict(c, at)
}

// pathVerdict fails a call whose path is missing at its ref.
func pathVerdict(c call, at *object) verdict {
	if pathExists(c, at) {
		return verdict{}
	}
	return verdict{finding: fmt.Sprintf("%s does not exist at %s", pathName(c), c.ref)}
}

// errorAt is the first error GitHub gave on the repo under alias or on one
// of call i's fields.
func (a answer) errorAt(alias string, i int) (gqlError, bool) {
	for _, e := range a.Errors {
		if e.on(alias, i) {
			return e, true
		}
	}
	return gqlError{}, false
}

// on reports whether e sits on the repo under alias, or on one of call i's
// fields there.
func (e gqlError) on(alias string, i int) bool {
	if len(e.Path) == 0 || e.Path[0] != alias {
		return false
	}
	if len(e.Path) == 1 {
		return true
	}
	field := fmt.Sprint(e.Path[1])
	return len(field) > 1 && field[1:] == strconv.Itoa(i)
}

// verdict skips a call in a repo hidden from the token and notes a refusal.
// Any other GraphQL error leaves the call unverified.
func (e gqlError) verdict(c call) (verdict, error) {
	switch {
	case e.Type == "NOT_FOUND" && len(e.Path) == 1:
		return verdict{note: fmt.Sprintf("skipped, %s cannot be read with this token", c.repo)}, nil
	case e.Type == "FORBIDDEN":
		return verdict{note: "skipped, GitHub answered " + e.Message}, nil
	}
	return verdict{}, fmt.Errorf("GitHub GraphQL on %s: %s", c.repo, e.Message)
}

// pathExists reports whether the workflow file, or an action folder's
// action.yml or action.yaml, exists as o.
func pathExists(c call, o *object) bool {
	if o == nil || isWorkflow(c.dir) {
		return o != nil
	}
	return slices.ContainsFunc(o.Entries, func(e entry) bool { return e.Name == "action.yml" || e.Name == "action.yaml" })
}

// pathName is the path a finding names: the workflow file, or the action
// metadata file the folder lacks.
func pathName(c call) string {
	if isWorkflow(c.dir) {
		return c.dir
	}
	return path.Join(c.dir, "action.yml")
}
