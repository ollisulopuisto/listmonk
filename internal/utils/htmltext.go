package utils

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var (
	reHiddenStyle = regexp.MustCompile(`(?i)(?:display\s*:\s*none|visibility\s*:\s*hidden)`)

	// Addresses that are of use to a reader outside the HTML.
	reTextLink = regexp.MustCompile(`(?i)^(?:https?|mailto|tel):`)
)

// HTMLToText renders an HTML e-mail body as readable plain text. Links are
// written as "text (url)". Hidden elements, such as preheaders, are left out.
// It returns an empty string if there's nothing to show.
func HTMLToText(body []byte) string {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return ""
	}

	w := textWriter{}
	w.walk(doc)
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
	if w.b.Len() > 0 {
		if w.breaks > 0 {
			w.b.WriteString(strings.Repeat("\n", w.breaks))
		} else if w.space {
			w.b.WriteByte(' ')
		}
	}
	w.breaks, w.space, w.marker = 0, false, false
	w.b.WriteString(s)
}

// text writes a text node with its whitespace collapsed, as a browser would.
func (w *textWriter) text(s string) {
	if w.pre {
		for i, line := range strings.Split(s, "\n") {
			if i > 0 {
				w.breaks++
			}
			w.write(strings.TrimRight(line, " \t\r"))
		}
		return
	}

	words := strings.Fields(s)
	if len(words) == 0 {
		w.space = w.space || s != ""
		return
	}
	if strings.TrimLeft(s, " \t\r\n\u00a0") != s {
		w.space = true
	}
	w.write(strings.Join(words, " "))
	w.space = strings.TrimRight(s, " \t\r\n\u00a0") != s
}

func (w *textWriter) children(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w.walk(c)
	}
}

func (w *textWriter) walk(n *html.Node) {
	if n.Type == html.TextNode {
		w.text(n.Data)
		return
	}
	if n.Type != html.ElementNode {
		w.children(n)
		return
	}
	if hasAttr(n, "hidden") || reHiddenStyle.MatchString(getAttr(n, "style")) {
		return
	}

	switch n.DataAtom {
	case atom.Head, atom.Style, atom.Script, atom.Title, atom.Template, atom.Noscript:

	case atom.Br:
		// Consecutive <br>s make an empty line, but never more than one.
		w.breaks = min(w.breaks+1, 2)
		w.space = false

	case atom.Hr:
		w.newline(2)
		w.write("---")
		w.newline(2)

	case atom.Img:
		w.text(getAttr(n, "alt"))

	case atom.A:
		w.link(n)

	case atom.Pre:
		w.newline(2)
		w.pre = true
		w.children(n)
		w.pre = false
		w.newline(2)

	case atom.Li:
		w.newline(1)
		w.write(listMarker(n))
		w.space, w.marker = true, true
		w.children(n)
		w.marker = false
		w.newline(1)

	case atom.P, atom.Ul, atom.Ol:
		// Keep lists tight: no empty lines around what's directly in an item.
		gap := 2
		if n.Parent != nil && n.Parent.DataAtom == atom.Li {
			gap = 1
		}
		w.newline(gap)
		w.children(n)
		w.newline(gap)

	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote, atom.Table:
		w.newline(2)
		w.children(n)
		w.newline(2)

	case atom.Div, atom.Section, atom.Article, atom.Header, atom.Footer, atom.Main, atom.Center,
		atom.Figure, atom.Figcaption, atom.Tr, atom.Dt, atom.Dd, atom.Address:
		w.newline(1)
		w.children(n)
		w.newline(1)

	case atom.Td, atom.Th:
		w.space = true
		w.children(n)
		w.space = true

	default:
		w.children(n)
	}
}

// link writes a link's text followed by its address, unless the text already
// is the address.
func (w *textWriter) link(n *html.Node) {
	start := w.b.Len()
	w.children(n)
	label := strings.TrimSpace(w.b.String()[start:])

	href := strings.TrimSpace(getAttr(n, "href"))
	if !reTextLink.MatchString(href) {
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
func listMarker(li *html.Node) string {
	if li.Parent == nil || li.Parent.DataAtom != atom.Ol {
		return "-"
	}

	num := 1
	if n, err := strconv.Atoi(getAttr(li.Parent, "start")); err == nil {
		num = n
	}
	for s := li.PrevSibling; s != nil; s = s.PrevSibling {
		if s.DataAtom == atom.Li {
			num++
		}
	}
	return strconv.Itoa(num) + "."
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}
