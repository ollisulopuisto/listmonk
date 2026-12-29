package email

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/knadh/listmonk/models"
	"github.com/knadh/smtppool/v2"
)

// newTestServer starts a minimal SMTP server that reports the envelope sender
// of each message as "name:address" and returns its config.
func newTestServer(t *testing.T, name string, got chan<- string, from ...string) Server {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				var (
					scan   = bufio.NewScanner(conn)
					inData bool
				)
				fmt.Fprint(conn, "220 test\r\n")
				for scan.Scan() {
					line := scan.Text()
					switch {
					case inData:
						if line == "." {
							inData = false
							fmt.Fprint(conn, "250 ok\r\n")
						}
					case strings.HasPrefix(line, "MAIL FROM:<"):
						addr, _, _ := strings.Cut(strings.TrimPrefix(line, "MAIL FROM:<"), ">")
						got <- name + ":" + addr
						fmt.Fprint(conn, "250 ok\r\n")
					case line == "DATA":
						inData = true
						fmt.Fprint(conn, "354 go\r\n")
					case line == "QUIT":
						fmt.Fprint(conn, "221 bye\r\n")
						return
					default:
						fmt.Fprint(conn, "250 ok\r\n")
					}
				}
			}()
		}
	}()

	return Server{
		Name:          name,
		TLSType:       "none",
		FromAddresses: from,
		Opt: smtppool.Opt{
			Host:            "127.0.0.1",
			Port:            ln.Addr().(*net.TCPAddr).Port,
			MaxConns:        1,
			IdleTimeout:     time.Second,
			PoolWaitTimeout: time.Second,
		},
	}
}

// One install must be able to send from several domains, through one shared
// SMTP server or through a separate server for each domain.
func TestPushMultipleDomains(t *testing.T) {
	got := make(chan string, 1)
	f := func(e *Emailer, from, expected string) {
		t.Helper()

		// Servers are picked at random, so repeat to catch wrong routing.
		for range 10 {
			if err := e.Push(models.Message{From: from, To: []string{"to@example.com"}, Subject: "s", Body: []byte("b")}); err != nil {
				t.Fatal(err)
			}
			if out := <-got; out != expected {
				t.Fatalf("from=%q: expected %q, got %q", from, expected, out)
			}
		}
	}

	shared, err := New(MessengerName, newTestServer(t, "shared", got))
	if err != nil {
		t.Fatal(err)
	}
	f(shared, "One <news@one.example>", "shared:news@one.example")
	f(shared, "Two <news@two.example>", "shared:news@two.example")

	routed, err := New(MessengerName,
		newTestServer(t, "one", got, "one.example"),
		newTestServer(t, "two", got, "two.example", "vip@one.example"))
	if err != nil {
		t.Fatal(err)
	}
	f(routed, "One <news@one.example>", "one:news@one.example")
	f(routed, "Two <News@Two.example>", "two:News@Two.example")
	f(routed, "vip@one.example", "two:vip@one.example")
}
