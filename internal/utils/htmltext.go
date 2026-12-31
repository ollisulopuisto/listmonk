package utils

import (
	"bytes"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// HTMLToText renders an HTML e-mail body as readable plain text. Links are
// written as "text (url)". Hidden elements, such as preheaders, are left out.
// It returns an empty string if there's nothing to show.
func HTMLToText(body []byte) string {
	w := textWriter{}
	w.convert(body)
	return w.b.String()
}

// textWriter accumulates text, holding back whitespace until there's text to
// follow it, so that nested blocks don't pile up empty lines.
type textWriter struct {
	b      strings.Builder
	breaks int
	space  bool
	pre    bool

	// Set after a list marker, to keep a block in the item on the same line.
	marker bool
}

// frame is an element that is open, kept so that its end tag knows what to
// close and what to add around the text it held.
type frame struct {
	a     atom.Atom
	start int    // buffer length when it opened, for a link's text
	href  string // a link's address
	items int    // list items written so far, for an ordered list's numbering
	num   int    // an ordered list's first number
}

// convert reads the body token by token and writes the text it holds. Reading
// tokens instead of a parsed tree keeps the work linear in the length of the
// body and saves building a node for every element of a mail that is mostly
// layout tables.
func (w *textWriter) convert(body []byte) {
	z := html.NewTokenizer(bytes.NewReader(body))

	// The text is shorter than the markup that carries it.
	w.b.Grow(len(body))

	var (
		stack    []frame
		skipping []atom.Atom // open elements whose content is dropped
	)

	for {
		switch tt := z.Next(); tt {
		case html.ErrorToken:
			w.closeLinks(&stack)
			return

		case html.TextToken:
			if len(skipping) == 0 {
				w.text(z.Text())
			}

		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			a := atom.Lookup(name)
			at := tokenAttrs(z)

			if len(skipping) > 0 {
				if !isVoid(a) {
					skipping = append(skipping, a)
				}
				continue
			}

			// A hidden element and everything in it is left out, as is an
			// element that holds no readable text. A slash before the closing
			// bracket means nothing here, as in HTML, so such an element stays
			// open until its end tag or the end of the body.
			if at.hidden || (at.hasStyle && hiddenStyle(at.style)) || isSkipped(a) {
				if !isVoid(a) {
					skipping = append(skipping, a)
				}
				continue
			}

			w.start(a, at, &stack)

		case html.EndTagToken:
			name, _ := z.TagName()
			a := atom.Lookup(name)

			// Inside a dropped element an end tag closes what it names, along
			// with anything left open inside it.
			if len(skipping) > 0 {
				for i := len(skipping) - 1; i >= 0; i-- {
					if skipping[i] == a {
						skipping = skipping[:i]
						break
					}
				}
				continue
			}

			w.end(a, &stack)
		}
	}
}

// start writes what belongs before an element's content.
func (w *textWriter) start(a atom.Atom, at attrs, stack *[]frame) {
	switch a {
	case atom.Br:
		// Consecutive <br>s make an empty line, but never more than one.
		w.breaks = min(w.breaks+1, 2)
		w.space = false

	case atom.Hr:
		w.newline(2)
		w.write("---")
		w.newline(2)

	case atom.Img:
		w.text(at.alt)

	case atom.A:
		// A link inside a link closes the outer one, as a parser does. The
		// link's text is whatever gets written between its tags.
		if f, ok := w.pop(stack, atom.A); ok {
			w.link(f)
		}
		*stack = append(*stack, frame{a: a, start: w.b.Len(), href: at.href})

	case atom.Pre:
		w.newline(2)
		w.pre = true
		*stack = append(*stack, frame{a: a})

	case atom.Li:
		w.newline(1)
		w.write(w.listMarker(*stack, at))
		w.space, w.marker = true, true
		*stack = append(*stack, frame{a: a})

	case atom.P, atom.Ul, atom.Ol:
		w.newline(blockGap(*stack))
		f := frame{a: a}
		if a == atom.Ol {
			f.num = 1
			if n, err := strconv.Atoi(string(at.start)); err == nil {
				f.num = n
			}
		}
		*stack = append(*stack, f)

	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote, atom.Table:
		w.newline(2)
		*stack = append(*stack, frame{a: a})

	case atom.Div, atom.Section, atom.Article, atom.Header, atom.Footer, atom.Main, atom.Center,
		atom.Figure, atom.Figcaption, atom.Tr, atom.Dt, atom.Dd, atom.Address:
		w.newline(1)
		*stack = append(*stack, frame{a: a})

	case atom.Td, atom.Th:
		w.space = true
		*stack = append(*stack, frame{a: a})

	default:
		if !isVoid(a) {
			*stack = append(*stack, frame{a: a})
		}
	}
}

// end writes what belongs after an element's content.
func (w *textWriter) end(a atom.Atom, stack *[]frame) {
	// An end tag with nothing open to close is left out, as a parser does.
	switch a {
	case atom.A:
		if f, ok := w.pop(stack, a); ok {
			w.link(f)
		}

	case atom.Pre:
		if _, ok := w.pop(stack, a); ok {
			w.pre = false
			w.newline(2)
		}

	case atom.Li:
		if _, ok := w.pop(stack, a); ok {
			w.marker = false
			w.newline(1)
		}

	case atom.P, atom.Ul, atom.Ol:
		if _, ok := w.pop(stack, a); ok {
			// Keep lists tight: no empty lines around what's directly in an item.
			w.newline(blockGap(*stack))
		}

	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote, atom.Table:
		if _, ok := w.pop(stack, a); ok {
			w.newline(2)
		}

	case atom.Div, atom.Section, atom.Article, atom.Header, atom.Footer, atom.Main, atom.Center,
		atom.Figure, atom.Figcaption, atom.Tr, atom.Dt, atom.Dd, atom.Address:
		if _, ok := w.pop(stack, a); ok {
			w.newline(1)
		}

	case atom.Td, atom.Th:
		if _, ok := w.pop(stack, a); ok {
			w.space = true
		}

	default:
		w.pop(stack, a)
	}
}

// isSkipped reports whether an element holds no readable text.
func isSkipped(a atom.Atom) bool {
	switch a {
	case atom.Head, atom.Style, atom.Script, atom.Title, atom.Template, atom.Noscript:
		return true
	}
	return false
}

// blockGap is the number of line breaks that separate a block from what came
// before it. What's directly in a list item stays on the item's line.
func blockGap(stack []frame) int {
	if n := len(stack); n > 0 && stack[n-1].a == atom.Li {
		return 1
	}
	return 2
}

// pop closes the innermost open element of the given kind, along with anything
// left open inside it, and returns its frame. A link left open inside it is
// written out first.
func (w *textWriter) pop(stack *[]frame, a atom.Atom) (frame, bool) {
	s := *stack
	for i := len(s) - 1; i >= 0; i-- {
		if s[i].a != a {
			continue
		}

		for j := len(s) - 1; j > i; j-- {
			switch s[j].a {
			case atom.A:
				w.link(s[j])
			case atom.Pre:
				// A <pre> that a parent's end tag closes stops being verbatim
				// there, and still ends with the blank line its own end tag
				// would have written.
				w.pre = false
				w.newline(2)
			}
		}

		*stack = s[:i]
		return s[i], true
	}
	return frame{}, false
}

// closeLinks writes out the links that the body left open.
func (w *textWriter) closeLinks(stack *[]frame) {
	s := *stack
	for i := len(s) - 1; i >= 0; i-- {
		if s[i].a == atom.A {
			w.link(s[i])
		}
	}
	*stack = s[:0]
}

// newline ensures that at least n line breaks precede the next text.
func (w *textWriter) newline(n int) {
	if w.marker {
		return
	}
	w.breaks = max(w.breaks, n)
	w.space = false
}

func (w *textWriter) write(s string) {
	if s == "" {
		return
	}
	w.flush()
	w.b.WriteString(s)
}

// writeBytes writes text, putting the held-back whitespace in front of it.
func (w *textWriter) writeBytes(s []byte) {
	if len(s) == 0 {
		return
	}
	w.flush()
	w.b.Write(s)
}

// flush puts the held-back whitespace in front of the next text.
func (w *textWriter) flush() {
	if w.b.Len() > 0 {
		for i := 0; i < w.breaks; i++ {
			w.b.WriteByte('\n')
		}
		if w.breaks == 0 && w.space {
			w.b.WriteByte(' ')
		}
	}
	w.breaks, w.space, w.marker = 0, false, false
}

// text writes a text node with its whitespace collapsed, as a browser would.
func (w *textWriter) text(s []byte) {
	if w.pre {
		for {
			i := bytes.IndexByte(s, '\n')
			if i < 0 {
				w.writeBytes(bytes.TrimRight(s, " \t\r"))
				return
			}
			w.writeBytes(bytes.TrimRight(s[:i], " \t\r"))
			w.breaks++
			s = s[i+1:]
		}
	}

	// Words are separated by any unicode space, as strings.Fields does, but
	// they're written as they're found instead of in a joined copy.
	n := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRune(s[i:])
		if unicode.IsSpace(r) {
			i += size
			continue
		}

		j := i
		for j < len(s) {
			r, size := utf8.DecodeRune(s[j:])
			if unicode.IsSpace(r) {
				break
			}
			j += size
		}

		if n == 0 {
			// A space before the first word pushes it away from what came before.
			if r, _ := utf8.DecodeRune(s); isCutSpace(r) {
				w.space = true
			}
		} else {
			w.b.WriteByte(' ')
		}
		w.writeBytes(s[i:j])

		n++
		i = j
	}

	if n == 0 {
		w.space = w.space || len(s) > 0
		return
	}
	if r, _ := utf8.DecodeLastRune(s); isCutSpace(r) {
		w.space = true
	}
}

// isCutSpace reports whether r is one of the spaces trimmed from the ends of a
// text node.
func isCutSpace(r rune) bool {
	switch r {
	case ' ', '\t', '\r', '\n', '\u00a0':
		return true
	}
	return false
}

// link writes a link's text followed by its address, unless the text already
// is the address.
func (w *textWriter) link(f frame) {
	label := strings.TrimSpace(w.b.String()[f.start:])

	href := strings.TrimSpace(f.href)
	if !isTextLink(href) {
		return
	}

	addr := href
	if len(addr) > 7 && strings.EqualFold(addr[:7], "mailto:") {
		addr, _, _ = strings.Cut(addr[7:], "?")
	}

	if label == "" {
		w.write(addr)
		return
	}
	if label == addr {
		return
	}

	// Keep the address on the line of its text, even if the text ended a block.
	breaks, space := w.breaks, w.space
	w.breaks, w.space = 0, true
	w.write("(" + addr + ")")
	w.breaks, w.space = breaks, space
}

// listMarker returns the bullet or the number of a list item.
func (w *textWriter) listMarker(stack []frame, at attrs) string {
	n := len(stack)
	if n == 0 || stack[n-1].a != atom.Ol {
		return "-"
	}

	// The list counts its items as they open.
	ol := &stack[n-1]
	ol.items++

	return strconv.Itoa(ol.num+ol.items-1) + "."
}

// attrs holds the attributes the converter reads. The values point into the
// tokenizer's buffer, so they are only read while the token is current; a
// link's address outlives its token and is copied.
type attrs struct {
	style    []byte
	alt      []byte
	start    []byte
	href     string
	hidden   bool
	hasStyle bool
}

// tokenAttrs reads the attributes of the token the tokenizer is on.
func tokenAttrs(z *html.Tokenizer) attrs {
	var at attrs
	for {
		k, v, more := z.TagAttr()
		switch string(k) {
		case "style":
			if !at.hasStyle {
				at.style, at.hasStyle = v, true
			}
		case "href":
			at.href = string(v)
		case "alt":
			at.alt = v
		case "start":
			at.start = v
		case "hidden":
			at.hidden = true
		}
		if !more {
			return at
		}
	}
}

// isVoid reports whether an element has no content and no end tag.
func isVoid(a atom.Atom) bool {
	switch a {
	case atom.Area, atom.Base, atom.Br, atom.Col, atom.Embed, atom.Hr, atom.Img, atom.Input,
		atom.Link, atom.Meta, atom.Param, atom.Source, atom.Track, atom.Wbr:
		return true
	}
	return false
}

// isTextLink reports whether an address is one worth writing out. Anchors,
// scripts and inline data are not.
func isTextLink(s string) bool {
	for _, p := range [...]string{"http:", "https:", "mailto:", "tel:"} {
		if len(s) >= len(p) && strings.EqualFold(s[:len(p)], p) {
			return true
		}
	}
	return false
}

// hiddenStyle reports whether a style attribute hides its element.
func hiddenStyle(s []byte) bool {
	return hasDecl(s, "display", "none") || hasDecl(s, "visibility", "hidden")
}

// hasDecl reports whether a style attribute declares prop with the value val,
// in any case and with any whitespace around the colon.
func hasDecl(s []byte, prop, val string) bool {
	for i := 0; i < len(s); {
		j := indexFold(s[i:], prop)
		if j < 0 {
			return false
		}
		i += j + len(prop)

		k := skipSpace(s, i)
		if k < len(s) && s[k] == ':' {
			k = skipSpace(s, k+1)
			if len(s)-k >= len(val) && strings.EqualFold(string(s[k:k+len(val)]), val) {
				return true
			}
		}
	}
	return false
}

// indexFold returns the index of sub in s, ignoring case, or -1.
func indexFold(s []byte, sub string) int {
	if len(sub) == 0 {
		return 0
	}

	// Only compare where the first letter matches, so that a long style
	// attribute is read once instead of once per position.
	c := sub[0]
	upper := c
	if 'a' <= c && c <= 'z' {
		upper = c - 'a' + 'A'
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i] != c && s[i] != upper {
			continue
		}
		if strings.EqualFold(string(s[i:i+len(sub)]), sub) {
			return i
		}
	}
	return -1
}

// skipSpace returns the index of the first byte at or after i that is not
// whitespace, as regular expressions count it.
func skipSpace(s []byte, i int) int {
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\n', '\f', '\r':
			i++
		default:
			return i
		}
	}
	return i
}
