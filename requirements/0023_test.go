package requirements

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/may-journal/fitness-checks/internal/config"
)

// ownTree is source in several languages, and otherTree is files of a repo that are no source of its own.
var (
	ownTree   = []string{"App/Main.swift", "cmd/shop/main.go", "scripts/sync.sh", "src/contests/list.ts", "web/cart.py"}
	otherTree = []string{"README.md", "ShopUITests/Cart.swift", "Requirements/Support/Shop.swift", "cmd/shop/main_test.go", "db/migrate/1.rb", "src/cart.spec.ts", "src/test/java/Cart.java", "vendor/lib/a.go", "web/test_cart.py"}
)

// ownUnder is which files of both trees a repo with settings calls its own source.
func ownUnder(t *testing.T, settings string) []string {
	t.Helper()
	root := t.TempDir()
	mustDo(t, os.WriteFile(filepath.Join(root, config.FileName), []byte(settings), 0o644))
	read, err := config.ReadSourceFolders(root)
	mustDo(t, err)
	return read.Own(slices.Concat(ownTree, otherTree))
}

func Test0023_1(t *testing.T) {
	t.Parallel()
	if got := ownUnder(t, `{}`); !slices.Equal(got, ownTree) {
		t.Errorf("source files = %v, want %v", got, ownTree)
	}
}

func Test0023_2(t *testing.T) {
	t.Parallel()
	if got := ownUnder(t, `{"sourceFolders":["App"]}`); !slices.Equal(got, ownTree[:1]) {
		t.Errorf("source files = %v, want only those in App", got)
	}
}
