package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// recorded is a recorded API answer whose description holds a long sentence.
const recorded = `{"results": [{"description": "` + "word word word word word word word word word word word word word word word word word word word word word word word word word word end." + `"}]}` + "\n"

func Test0006_1(t *testing.T) {
	t.Parallel()
	t.Run("0006.1.1 a recorded answer under tests passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{"tests/replay/lookup.json": recorded})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0006.1.2 a recorded answer under fixtures or __fixtures__ passes", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{"src/fixtures/lookup.json": recorded, "web/__fixtures__/lookup.json": recorded})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0006_2(t *testing.T) {
	t.Parallel()
	t.Run("0006.2 a copy file outside a fixture folder still fails on a long sentence", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{"config/lookup.json": recorded})
		acceptance.Sees(t, out, code, 1, "config/lookup.json:1: a sentence has 27 words (max 23)")
	})
}

func Test0006_3(t *testing.T) {
	t.Parallel()
	t.Run("0006.3 explain names the skipped fixture folders", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", nil), nil, "explain", "prose-budget")
		acceptance.Sees(t, out, code, 0, "tests", "fixtures", "__fixtures__")
	})
}
