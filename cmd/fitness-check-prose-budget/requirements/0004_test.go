package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// listing is where fastlane keeps the App Store description.
const listing = "fastlane/metadata/en-US/description.txt"

func Test0004_1(t *testing.T) {
	t.Parallel()
	t.Run("0004.1.1 a long sentence on a line of store copy fails naming the line with the count", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{listing: "Write a caption.\n\n" + acceptance.LongSentence})
		acceptance.Sees(t, out, code, 1, listing+":3: a sentence has 30 words (max 23)")
	})
	t.Run("0004.1.2 a long bullet fails as a list item", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{listing: "Features:\n• " + acceptance.LongSentence + "- " + acceptance.LongSentence})
		acceptance.Sees(t, out, code, 1, listing+":2: a list item has 30 words (max 23)", listing+":3: a list item has 30 words (max 23)")
	})
	t.Run("0004.1.3 many short lines and bullets and paragraphs pass", func(t *testing.T) {
		t.Parallel()
		copy := strings.Repeat("Write a caption on any photo\nKeep it with the photo. Read it later. Share it. Print it. Smile.\n\n", 6) +
			strings.Repeat("• Captions stay in your library\n", 12)
		out, code := proseBudget(t, map[string]string{listing: copy})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0004.1.4 a long keyword list passes", func(t *testing.T) {
		t.Parallel()
		keywords := strings.TrimSuffix(strings.Repeat("photo, caption, journal, ", 12), ", ") + "\n"
		out, code := proseBudget(t, map[string]string{"fastlane/metadata/en-US/keywords.txt": "Words people search for in the store\n" + keywords})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0004.1.5 a repo's lower sentence limit judges the copy", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{
			".fitnessrc.json": `{"proseBudget": {"maxSentenceWords": 5}}` + "\n",
			listing:           "This line has exactly seven short words.\n",
		})
		acceptance.Sees(t, out, code, 1, listing+":1: a sentence has 7 words (max 5)")
	})
}
