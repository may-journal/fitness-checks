package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	acceptance.ReadsOnly(t, "localized-text", "App/Words.xcstrings", "README.md")
}
