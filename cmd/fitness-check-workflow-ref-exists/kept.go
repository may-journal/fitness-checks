// cspell:ignore diskv peterbourgon

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"time"

	"github.com/peterbourgon/diskv/v3"
)

// keptFolder is the folder, inside fitness's cache folder, holding one file for each call GitHub verified.
const keptFolder = "workflow-ref-exists"

// movingFor is how long a verified tag or branch call is trusted, since a tag can move and a branch can go.
// A day bounds how stale a local pass can be, and CI reads each one live.
const movingFor = 24 * time.Hour

// kept remembers, between runs, the calls GitHub verified, and a nil kept remembers nothing.
type kept struct {
	disk *diskv.Diskv
	// live is true in CI, where only a call pinned to a full sha is trusted.
	live bool
}

// openKept opens the remembered calls under fitness's cache folder, or returns nil where no such folder resolves.
func openKept() *kept {
	dir := cacheDir()
	if dir == "" {
		return nil
	}
	dir = filepath.Join(dir, keptFolder)
	return &kept{
		disk: diskv.New(diskv.Options{BasePath: dir, TempDir: filepath.Join(dir, "tmp"), PathPerm: 0o700, FilePerm: 0o600}),
		live: os.Getenv("CI") != "",
	}
}

// cacheDir is fitness's cache folder as the runner resolves it, or empty when none resolves.
// It is FITNESS_CACHE_DIR, else fitness under XDG_CACHE_HOME, else ~/.cache/fitness.
func cacheDir() string {
	if dir := os.Getenv("FITNESS_CACHE_DIR"); dir != "" {
		return dir
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "fitness")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cache", "fitness")
}

// keptKey names c's file: a hash of the repo, path and ref it calls.
func keptKey(c call) string {
	sum := sha256.Sum256([]byte(c.repo + "\n" + c.dir + "\n" + c.ref))
	return hex.EncodeToString(sum[:])
}

// verified reports whether an earlier run verified c and that answer still holds.
// A full sha names one commit, so its answer holds for good, and a tag or branch answer holds for movingFor outside CI.
func (k *kept) verified(c call) bool {
	at, ok := k.verifiedAt(c)
	if !ok || shaRe.MatchString(c.ref) {
		return ok
	}
	age := time.Since(at)
	return !k.live && age >= 0 && age < movingFor
}

// verifiedAt is when an earlier run verified c, and false when none did or the record cannot be read.
func (k *kept) verifiedAt(c call) (time.Time, bool) {
	if k == nil {
		return time.Time{}, false
	}
	raw, err := k.disk.Read(keptKey(c))
	if err != nil {
		return time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, string(raw))
	return at, err == nil
}

// remember records that GitHub verified c now, and a write that fails only costs the next run a read.
func (k *kept) remember(c call) {
	if k == nil {
		return
	}
	_ = k.disk.Write(keptKey(c), []byte(time.Now().UTC().Format(time.RFC3339)))
}
