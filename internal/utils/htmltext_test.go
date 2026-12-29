package utils

import "testing"

func TestHTMLToText(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"nothing visible", `<html><head><title>x</title><style>p{}</style></head><body><img src="px.png" alt=""></body></html>`, ""},
		{"paragraphs", "<h1>Otsikko</h1>\n<p>Yksi\n  kaksi</p><p>Kolme<br>neljä</p>", "Otsikko\n\nYksi kaksi\n\nKolme\nneljä"},
		{"inline", `<p>Hei <b>sinä</b>, <i>moi</i>!</p>`, "Hei sinä, moi!"},
		{"entities", `<p>a &amp; b&nbsp;c &auml;</p>`, "a & b c ä"},
		{"link", `<p>Katso <a href="https://a.fi/?x=1&amp;y=2">sivu</a>.</p>`, "Katso sivu (https://a.fi/?x=1&y=2)."},
		{"link same as text", `<a href="https://a.fi">https://a.fi</a>`, "https://a.fi"},
		{"image link", `<a href="https://a.fi"><img src="x"></a>`, "https://a.fi"},
		{"image link with alt", `<a href="https://a.fi"><img src="x" alt="Kuva"></a>`, "Kuva (https://a.fi)"},
		{"block in link", `<a href="https://a.fi"><p>Tilaa</p></a><p>b</p>`, "Tilaa (https://a.fi)\n\nb"},
		{"mailto", `<a href="mailto:a@b.fi?subject=x">a@b.fi</a>`, "a@b.fi"},
		{"anchor", `<a href="#top">Ylös</a>`, "Ylös"},
		{"tel", `<a href="tel:+358401234567">Soita</a>`, "Soita (tel:+358401234567)"},
		{"data link", `<a href="data:text/html,x">a</a>`, "a"},
		{"script link", `<a href="JavaScript:x()">a</a>`, "a"},
		{"lists", `<p>x</p><ul><li>a</li><li><p>b</p><ol start="3"><li>c</li><li>d</li></ol></li></ul><p>y</p>`, "x\n\n- a\n- b\n3. c\n4. d\n\ny"},
		{"editor list", `<ul><li><p>a</p></li><li><p>b</p></li></ul><p>c</p>`, "- a\n- b\n\nc"},
		{"hidden", `<div style="display: none">piilo</div><p hidden>piilo</p><p>näkyy</p>`, "näkyy"},
		{"comments", `<!--[if mso]><p>mso</p><![endif]--><p>a</p><script>b</script>`, "a"},
		{"layout tables", `<table><tr><td><table><tr><td><p>a</p></td></tr></table></td></tr><tr><td>b</td><td>c</td></tr></table>`, "a\n\nb c"},
		{"pre", "<pre>a  b\n\n  c</pre>", "a  b\n\n  c"},
		{"many breaks", "a<br><br><br><br>b", "a\n\nb"},
		{"rule", "<p>a</p><hr><p>b</p>", "a\n\n---\n\nb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTMLToText([]byte(tt.in)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
