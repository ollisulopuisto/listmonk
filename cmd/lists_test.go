package main

import (
	"strings"
	"testing"

	"github.com/knadh/listmonk/models"
)

func TestIsValidListSender(t *testing.T) {
	f := func(s string, expected bool) {
		t.Helper()
		if out := isValidListSender(s); out != expected {
			t.Fatalf("%q: expected %v, got %v", s, expected, out)
		}
	}

	f("", true)
	f("news@one.example", true)
	f("One News <news@one.example>", true)
	f("one.example", false)
	f("One <news@one.example>\r\nBcc: x@evil.example", false)
	f("{{ .Subscriber.Email }}", false)
	f("a@b.example, c@d.example", false)
	f(strings.Repeat("a", stdInputMaxLen)+"@one.example", false)
}

// A confirmation e-mail must never cover lists that have different senders.
func TestGroupListsBySender(t *testing.T) {
	groups := groupListsBySender([]models.List{
		{Name: "a", FromEmail: "one"}, {Name: "b"}, {Name: "c", FromEmail: "two"}, {Name: "d", FromEmail: "one"}, {Name: "e"},
	})

	var out []string
	for _, g := range groups {
		names := ""
		for _, l := range g {
			names += l.Name
		}
		out = append(out, g[0].FromEmail+":"+names)
	}
	if s := strings.Join(out, " "); s != "one:ad :be two:c" {
		t.Fatalf("unexpected groups: %q", s)
	}
}
