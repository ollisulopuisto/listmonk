package utils

import (
	"encoding/json"
	"os"
	"testing"
)

// corpusCase is one input and the text HTMLToText makes of it.
type corpusCase struct {
	Name string `json:"name"`
	In   string `json:"in"`
	Want string `json:"want"`
}

// loadCorpus reads the recorded cases. The expectations in
// testdata/htmltext_corpus.json were generated from the implementation as it
// stood before the converter was rewritten to read tokens instead of a parsed
// tree, so the cases hold it to its previous output.
func loadCorpus(tb testing.TB) []corpusCase {
	tb.Helper()

	b, err := os.ReadFile("testdata/htmltext_corpus.json")
	if err != nil {
		tb.Fatalf("read corpus: %v", err)
	}

	var cases []corpusCase
	if err := json.Unmarshal(b, &cases); err != nil {
		tb.Fatalf("decode corpus: %v", err)
	}
	if len(cases) == 0 {
		tb.Fatal("corpus is empty")
	}

	return cases
}

func TestHTMLToTextCorpus(t *testing.T) {
	for _, c := range loadCorpus(t) {
		t.Run(c.Name, func(t *testing.T) {
			if got := HTMLToText([]byte(c.In)); got != c.Want {
				t.Errorf("got %q, want %q", got, c.Want)
			}
		})
	}
}
