package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// listing is where fastlane keeps a store description.
const listing = "fastlane/metadata/en-US/description.txt"

// shortPara is a paragraph of two short sentences, which passes every limit.
const shortPara = "Keep it with the photo. Read it later.\n"

func Test0004_1(t *testing.T) {
	t.Parallel()
	t.Run("0004.1.1 a long sentence on a line of copy fails naming the line with the count", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{listing: "Write a caption.\n\n" + acceptance.LongSentence})
		acceptance.Sees(t, out, code, 1, listing+":3: a sentence has 30 words (max 23)")
	})
	t.Run("0004.1.2 a long bullet fails as a list item", func(t *testing.T) {
		t.Parallel()
		out, code := proseBudget(t, map[string]string{listing: "Features:\n• " + acceptance.LongSentence + "- " + acceptance.LongSentence})
		acceptance.Sees(t, out, code, 1, listing+":2: a list item has 30 words (max 23)", listing+":3: a list item has 30 words (max 23)")
	})
	t.Run("0004.1.3 a run of too many bullets fails at the first item past the limit", func(t *testing.T) {
		t.Parallel()
		copy := "Write a caption.\n\n" + strings.Repeat("• Captions stay in your library\n", 9)
		out, code := proseBudget(t, map[string]string{listing: copy})
		acceptance.Sees(t, out, code, 1, listing+":11: a list has more than 8 items at level 1")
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

func Test0004_2(t *testing.T) {
	t.Parallel()
	t.Run("0004.2.1 a paragraph of too many sentences fails at its first line", func(t *testing.T) {
		t.Parallel()
		copy := "Write a caption.\n\nWrite a caption on any photo\nKeep it with the photo. Read it later. Share it. Print it.\n"
		out, code := proseBudget(t, map[string]string{listing: copy})
		acceptance.Sees(t, out, code, 1, listing+":3: a paragraph has 5 sentences (max 4)")
	})
	t.Run("0004.2.2 too many paragraphs under one heading line fail naming the heading", func(t *testing.T) {
		t.Parallel()
		copy := "Write a caption.\n\nFEATURES\n\n" + strings.Repeat(shortPara+"\n", 4)
		out, code := proseBudget(t, map[string]string{listing: copy})
		acceptance.Sees(t, out, code, 1, listing+`:3: section "FEATURES" has 4 paragraphs (max 3)`)
	})
	t.Run("0004.2.3 a heading line before each few paragraphs starts a new section", func(t *testing.T) {
		t.Parallel()
		copy := "Write a caption.\n\n" + strings.Repeat("Why you will love it\n\n"+strings.Repeat(shortPara+"\n", 3), 4) +
			"Features:\n" + strings.Repeat("• Captions stay in your library\n", 8)
		out, code := proseBudget(t, map[string]string{listing: copy})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0004_3(t *testing.T) {
	t.Parallel()
	t.Run("0004.3.1 many short values pass since none runs into the next", func(t *testing.T) {
		t.Parallel()
		var values []string
		for i := 0; i < 40; i++ {
			values = append(values, `"Keep each caption with its photo and read it later."`)
		}
		out, code := proseBudget(t, map[string]string{"app/strings.json": "[\n" + strings.Join(values, ",\n") + "\n]\n"})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0004.3.2 a value of too many sentences fails at its line", func(t *testing.T) {
		t.Parallel()
		value := `"Write it. Keep it. Read it. Share it. Print it."`
		out, code := proseBudget(t, map[string]string{"app/strings.json": "{\n  \"intro\": " + value + "\n}\n"})
		acceptance.Sees(t, out, code, 1, "app/strings.json:2: a paragraph has 5 sentences (max 4)")
	})
}
