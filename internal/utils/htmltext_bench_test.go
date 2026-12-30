package utils

import "testing"

// BenchmarkHTMLToText measures the conversion on the largest campaign body in
// the corpus, which is the size a real newsletter body has.
func BenchmarkHTMLToText(b *testing.B) {
	var body []byte
	for _, c := range loadCorpus(b) {
		if len(c.In) > len(body) {
			body = []byte(c.In)
		}
	}
	if len(body) == 0 {
		b.Fatal("no corpus case")
	}

	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if out := HTMLToText(body); len(out) == 0 {
			b.Fatal("empty output")
		}
	}
}
