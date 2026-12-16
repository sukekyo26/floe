package cli

import (
	"bytes"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"floe/internal/ask"
	"floe/internal/daemon"
	"floe/internal/usererr"
)

// floe answers --wait reads a server that stopped answering again for serverGone, and then tells it, starting none in
// its place: only the first read starts a server.
func TestAnswersWaitServerGone(t *testing.T) {
	SetAnswersWait()
	t.Parallel()

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port //nolint:forcetypeassert,errcheck // a TCP listener's
	if err = ln.Close(); err != nil {
		t.Fatal(err)
	}
	waitGone(t, port)
	if p := daemon.Probe(t.Context(), daemon.Base(port)); p.State != daemon.Down {
		t.Errorf("a server was started on the port: %+v", p)
	}
}

// A server that takes the connection and answers nothing is one gone too: each read gives up after answersRead.
func TestAnswersWaitServerSilent(t *testing.T) {
	SetAnswersWait()
	t.Parallel()

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() }) //nolint:errcheck // the test's own
	go func() {
		var held []net.Conn
		for {
			c, err := ln.Accept()
			if err != nil {
				for _, c := range held {
					_ = c.Close() //nolint:errcheck // the test's own
				}
				return
			}
			held = append(held, c)
		}
	}()
	waitGone(t, ln.Addr().(*net.TCPAddr).Port) //nolint:forcetypeassert,errcheck // a TCP listener's
}

// waitGone waits for the answers of the server at port, with no limit, and wants it told gone after serverGone.
func waitGone(t *testing.T, port int) {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"waitAnswers":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	vars := homeVars(dir)
	vars["FLOE_DIR"], vars["FLOE_PORT"] = dir, strconv.Itoa(port)
	var out bytes.Buffer
	_, a := newRoot(Env{Stdout: &out, Stderr: &out, Dir: dir, Getenv: func(key string) string { return vars[key] }}, &out)
	got := ask.Page{Version: 1, Confirmed: false, WaitAnswers: false, Questions: []ask.Asked{{
		Question: ask.Question{ID: "pick", Number: 1, Question: "Pick", Options: []string{"a", "b"}, Recommend: ""},
	}}}
	began := time.Now()
	_, err := a.waitAnswers(t.Context(), client{base: daemon.Base(port)}, "q", got, 0)
	if e, ok := errors.AsType[*usererr.Error](err); !ok || e.Key != "cli_answers_no_server" || time.Since(began) < serverGone {
		t.Errorf("waited %s: %v", time.Since(began), err)
	}
}

// floe answers prints an answer by OK, of a question with no options, as the text "OK", and leaves the others as
// they are: words under Another answer, none picked of many, a stale answer, and no answer.
func TestAnswersPrintOK(t *testing.T) {
	t.Parallel()

	ok := []string{}
	tests := []struct {
		name    string
		options []string
		answer  *ask.Answer
		want    string
	}{
		{"by OK", ok, &ask.Answer{Picked: []string{}}, `"text": "OK"`},
		{"words in place of OK", ok, &ask.Answer{Picked: []string{}, Text: "at one"}, `"text": "at one"`},
		{"many, none picked", []string{"a", "b"}, &ask.Answer{Picked: []string{}}, `"text": ""`},
		{"stale", ok, &ask.Answer{Picked: []string{}, Stale: true}, `"text": ""`},
		{"no answer", ok, nil, `"answer": null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			dir := t.TempDir()
			vars := homeVars(dir)
			_, a := newRoot(Env{Stdout: &out, Stderr: &out, Dir: dir, Getenv: func(key string) string { return vars[key] }}, &out)
			got := ask.Page{Version: 1, Questions: []ask.Asked{{ //nolint:exhaustruct // the rest unprinted
				Question: ask.Question{ID: "q", Question: "Q", Options: tt.options, Many: true}, //nolint:exhaustruct // as written
				Answer:   tt.answer,
			}}}
			if err := a.printAnswers("p", got); err != nil || !strings.Contains(out.String(), tt.want) {
				t.Errorf("printed %s, %v; want %s in it", out.String(), err, tt.want)
			}
		})
	}
}

// floe answers tells a read it could not record in a line on stderr, of what the user sees, and goes on.
func TestAnswersReadUntold(t *testing.T) {
	t.Parallel()

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port //nolint:forcetypeassert,errcheck // a TCP listener's
	if err = ln.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	dir := t.TempDir()
	vars := homeVars(dir)
	_, a := newRoot(Env{Stdout: &out, Stderr: &out, Dir: dir, Getenv: func(key string) string { return vars[key] }}, &out)
	a.tellRead(t.Context(), client{base: daemon.Base(port)}, "q", ask.Page{Version: 1, Seen: "x"}) //nolint:exhaustruct // the rest unread
	if got := out.String(); !strings.HasPrefix(got, "could not tell floe the answers were read (") ||
		!strings.HasSuffix(got, "the answers are as printed above\n") {
		t.Errorf("told %q", got)
	}
}
