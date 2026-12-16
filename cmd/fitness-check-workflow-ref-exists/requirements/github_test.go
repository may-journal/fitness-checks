package requirements

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// repo is what one fake repository holds, or how GitHub refuses it.
type repo struct {
	tags, branches, commits []string
	// paths maps `ref:path` to the names a folder lists, nil for a file.
	paths map[string][]string
	// hidden answers NOT_FOUND, as GitHub does for a repo the token cannot read.
	hidden bool
	// refused answers FORBIDDEN with this message.
	refused string
	// failed answers an error of no known type with this message.
	failed string
}

// fakeGitHub is a GraphQL endpoint answering from a world of repos, as
// GitHub does, and logging every request it gets.
type fakeGitHub struct {
	world map[string]repo
	// wait delays every answer, as a slow service does.
	wait time.Duration
	// answer, when set, is the whole body of every answer.
	answer string
	// hangUp closes every connection unanswered.
	hangUp bool

	mu       sync.Mutex
	requests []fakeRequest
}

// fakeRequest is one request the fake got: its Authorization header and
// each question it asked, as `owner/repo argument`.
type fakeRequest struct {
	auth  string
	asked []string
}

var (
	// repoField matches one aliased repository field with its owner and name.
	repoField = regexp.MustCompile(`(\w+)\s*:\s*repository\(\s*owner\s*:\s*("[^"]*")\s*,\s*name\s*:\s*("[^"]*")\s*\)`)
	// subField matches one aliased ref or object field with its one argument.
	subField = regexp.MustCompile(`(\w+)\s*:\s*(ref|object)\(\s*\w+\s*:\s*("(?:[^"\\]|\\.)*")\s*\)`)
)

// serve starts the fake and returns the environment that points fitness at it.
func (f *fakeGitHub) serve(t *testing.T) []string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(srv.Close)
	return []string{"GITHUB_API_URL=" + srv.URL}
}

func (f *fakeGitHub) handle(w http.ResponseWriter, r *http.Request) {
	if f.hangUp {
		hangUp(w)
		return
	}
	q, ok := graphqlQuery(r)
	if !ok {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return
	}
	data, errs, asked := f.resolve(q)
	f.mu.Lock()
	f.requests = append(f.requests, fakeRequest{auth: r.Header.Get("Authorization"), asked: asked})
	f.mu.Unlock()
	time.Sleep(f.wait)
	w.Header().Set("Content-Type", "application/json")
	if f.answer != "" {
		_, _ = w.Write([]byte(f.answer))
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "errors": errs})
}

// hangUp closes the connection with no answer, as a dead service does.
func hangUp(w http.ResponseWriter) {
	if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
		_ = conn.Close()
	}
}

// graphqlQuery is the query a POST to /graphql carries.
func graphqlQuery(r *http.Request) (string, bool) {
	var body struct {
		Query string `json:"query"`
	}
	ok := r.Method == http.MethodPost && r.URL.Path == "/graphql" && json.NewDecoder(r.Body).Decode(&body) == nil
	return body.Query, ok
}

// resolve answers each repository field of query from the world, returning
// the data, the errors and every question asked.
func (f *fakeGitHub) resolve(query string) (map[string]any, []map[string]any, []string) {
	data := map[string]any{}
	var errs []map[string]any
	var asked []string
	at := repoField.FindAllStringSubmatchIndex(query, -1)
	for i, m := range at {
		end := len(query)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		alias := query[m[2]:m[3]]
		name := unquote(query[m[4]:m[5]]) + "/" + unquote(query[m[6]:m[7]])
		r := f.world[name]
		var fields map[string]any
		fields, asked = r.fields(name, query[m[1]:end], asked)
		data[alias] = fields
		if refusal := r.refusal(name, alias); refusal != nil {
			data[alias] = nil
			errs = append(errs, refusal)
		}
	}
	return data, errs, asked
}

// refusal is the GraphQL error the repo answers with, or nil.
func (r repo) refusal(name, alias string) map[string]any {
	switch {
	case r.hidden:
		return map[string]any{"type": "NOT_FOUND", "path": []string{alias}, "message": "Could not resolve to a Repository with the name '" + name + "'."}
	case r.refused != "":
		return map[string]any{"type": "FORBIDDEN", "path": []string{alias}, "message": r.refused}
	case r.failed != "":
		return map[string]any{"path": []string{alias}, "message": r.failed}
	}
	return nil
}

// fields answers each ref and object field in block, logging each question.
func (r repo) fields(name, block string, asked []string) (map[string]any, []string) {
	out := map[string]any{}
	for _, m := range subField.FindAllStringSubmatch(block, -1) {
		arg := unquote(m[3])
		asked = append(asked, name+" "+arg)
		if m[2] == "ref" {
			out[m[1]] = r.ref(arg)
		} else {
			out[m[1]] = r.object(arg)
		}
	}
	return out, asked
}

// ref answers a ref field: its name when the repo holds that tag or branch.
func (r repo) ref(qualified string) any {
	if tag, ok := strings.CutPrefix(qualified, "refs/tags/"); ok && slices.Contains(r.tags, tag) {
		return map[string]string{"name": tag}
	}
	if branch, ok := strings.CutPrefix(qualified, "refs/heads/"); ok && slices.Contains(r.branches, branch) {
		return map[string]string{"name": branch}
	}
	return nil
}

// object answers an object field: a commit by sha, or a file or folder at
// `ref:path`.
func (r repo) object(expression string) any {
	if !strings.Contains(expression, ":") {
		return r.commit(expression)
	}
	names, ok := r.paths[expression]
	switch {
	case !ok:
		return nil
	case names == nil:
		return map[string]string{"__typename": "Blob"}
	}
	var entries []map[string]string
	for _, n := range names {
		entries = append(entries, map[string]string{"name": n})
	}
	return map[string]any{"__typename": "Tree", "entries": entries}
}

// commit answers an object field naming a sha: a commit when the repo holds it.
func (r repo) commit(sha string) any {
	if slices.Contains(r.commits, sha) {
		return map[string]string{"__typename": "Commit"}
	}
	return nil
}

// unquote reads a GraphQL string literal.
func unquote(s string) string {
	var out string
	_ = json.Unmarshal([]byte(s), &out)
	return out
}

// got returns every request the fake got so far.
func (f *fakeGitHub) got() []fakeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// asked returns every question the fake got, across requests.
func (f *fakeGitHub) asked() []string {
	var out []string
	for _, r := range f.got() {
		out = append(out, r.asked...)
	}
	return out
}
