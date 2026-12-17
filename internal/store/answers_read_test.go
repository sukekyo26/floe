package store_test

import (
	"strings"
	"testing"
	"time"

	"floe/internal/store"
)

// readPage is a page of the store as floe answers and the management page read and write it, for the tests of what is
// told of floe answers' read (ask.Page's Read).
type readPage struct {
	t *testing.T
	s *store.Store
	// version is the last one published
	version int
	publish func(asks, text string)
}

// readAsks asks pick and day, and readText is the text a comment goes on.
const (
	readAsks = "          - {id: pick, question: Pick?, options: [a, b]}\n          - {id: day, question: Which day?, options: [a, b]}\n"
	readText = "Codes are shown once."
)

func newReadPage(t *testing.T, wait bool) *readPage {
	t.Helper()

	s, _ := newStore(t)
	dw := floeDrawing(t)
	if _, err := s.SetSettings(store.SettingsEdit{Theme: nil, TaskMode: nil, WaitAnswers: &wait}); err != nil {
		t.Fatal(err)
	}
	p := &readPage{t: t, s: s, version: 0, publish: nil}
	p.publish = func(asks, text string) {
		t.Helper()
		src := "lang: en\ntemplate: report\ntitle: T\nsections:\n  - parts:\n      - text: '" + text + "'\n"
		if asks != "" {
			src += "      - asks:\n" + asks
		}
		publish(t, s, dw, "q.yaml", src, nil, store.Options{Slug: new("q")})
		p.version++
	}
	p.publish(readAsks, readText)
	return p
}

func (p *readPage) ok(err error) {
	p.t.Helper()
	if err != nil {
		p.t.Fatal(err)
	}
}

func (p *readPage) answer(id string, option int) {
	p.t.Helper()
	_, err := p.s.Answer("q", id, []int{option}, "", p.version)
	p.ok(err)
}

func (p *readPage) query(id string) {
	p.t.Helper()
	_, err := p.s.Query("q", id, "Why?", p.version)
	p.ok(err)
}

func (p *readPage) comment() string {
	p.t.Helper()
	c, err := p.s.Comment("q", "#/sections/0/parts/0/text", "How many?", p.version)
	p.ok(err)
	return c.ID
}

// read reads the answers as floe answers does, in a later millisecond than what was written before it.
func (p *readPage) read() {
	p.t.Helper()
	time.Sleep(2 * time.Millisecond) // the times are of milliseconds
	got, err := p.s.Answers("q")
	p.ok(err)
	p.ok(p.s.ReadBy("q", p.version, got.Seen))
}

// told checks what the management page is told of the read, and returns its time.
func (p *readPage) told(what, want string) string {
	p.t.Helper()
	got, err := p.s.Answers("q")
	p.ok(err)
	if got.Read != want {
		p.t.Errorf("%s: read %q, want %q", what, got.Read, want)
	}
	return got.ReadAt
}

// A publish keeps the read of what the reader wrote, its time too, a question decided with what was asked back on it
// among them, but not that of words changed before it, though they are changed back on the version published.
func TestReadKeptByPublish(t *testing.T) {
	t.Parallel()

	p := newReadPage(t, false)
	p.answer("pick", 0)
	p.query("day")
	p.read()
	at := p.told("read", "read")
	time.Sleep(2 * time.Millisecond)
	p.publish(readAsks, "Ten codes are shown once.")
	if now := p.told("published since", "read"); now != at {
		t.Errorf("a publish moved the read's time from %s to %s", at, now)
	}
	decided := strings.Replace(readAsks, "Which day?, options: [a, b]", "Which day?, options: [a, b], decided: a", 1)
	p.publish(decided, readText)
	p.told("the question asked back on decided", "read")

	p.answer("pick", 1)
	p.told("changed", "changed")
	p.publish(decided, "Five codes are shown once.")
	p.told("changed, then published", "")
	p.answer("pick", 0)
	p.publish(decided, readText)
	p.told("changed back on a version not read, then published", "")
}

// A publish that shows again what the version read did not (a question taken off and asked again, one no longer decided,
// one whose words are back as an answer to it has them) keeps no read: the agent has not read it.
func TestReadOfShownAgain(t *testing.T) {
	t.Parallel()

	day := "          - {id: day, question: Which day?, options: [a, b]}\n"
	decided := strings.Replace(readAsks, "Which day?, options: [a, b]", "Which day?, options: [a, b], decided: a", 1)
	for _, c := range []struct {
		what, hidden string
		write        func(p *readPage)
	}{
		{"an answer, its question taken off", strings.Replace(readAsks, day, "", 1), func(p *readPage) { p.answer("day", 0) }},
		{"a question asked back, then decided", decided, func(p *readPage) { p.query("day") }},
		{"an answer stale", strings.Replace(readAsks, "Which day?", "What day?", 1), func(p *readPage) { p.answer("day", 0) }},
	} {
		p := newReadPage(t, false)
		p.answer("pick", 0)
		p.read()
		c.write(p)
		p.publish(c.hidden, readText)
		p.read()
		p.told(c.what, "read")
		p.publish(readAsks, readText)
		p.told(c.what+", shown again", "")
		p.read()
		p.told(c.what+", shown again and read", "read")
	}
}

// The same answer given again to a question changed since is told of as a change, whether the agent read the answers
// on the version that changed it or not.
func TestReadOfStaleAnswer(t *testing.T) {
	t.Parallel()

	for _, again := range []bool{false, true} {
		p := newReadPage(t, false)
		p.answer("pick", 0)
		p.answer("day", 0)
		p.read()
		p.publish(strings.Replace(readAsks, "Pick?", "Pick one?", 1), readText)
		if again {
			p.read()
		}
		p.told("the question changed", "read")
		p.answer("pick", 0)
		p.told("the same answer again", "changed")
	}
}

// A reply changes nothing of the agent's read, nor does a comment replied to once deleted; one not replied to does.
func TestReadOfReplies(t *testing.T) {
	t.Parallel()

	p := newReadPage(t, false)
	p.answer("pick", 0)
	p.query("day")
	first, second := p.comment(), p.comment()
	p.read()
	_, err := p.s.ReplyComment("q", first, "Ten.", p.version)
	p.ok(err)
	p.told("a comment replied to", "read")
	_, err = p.s.Reply("q", "day", "So.", p.version)
	p.ok(err)
	p.told("a question replied to", "read")
	p.ok(p.s.Uncomment("q", first, p.version))
	p.told("the comment replied to deleted", "read")
	p.ok(p.s.Uncomment("q", second, p.version))
	p.told("the comment not replied to deleted", "changed")
	third := p.comment()
	_, err = p.s.ReplyComment("q", third, "Ten.", p.version)
	p.ok(err)
	p.ok(p.s.Uncomment("q", third, p.version))
	p.told("a comment deleted with changes not read", "changed")
}

// While agents wait for answers, a read is told of once the answers are confirmed, a comment after it as a change;
// with no question left to answer there is none to confirm, and a read of the comments is told of at once.
func TestReadWhileAgentsWait(t *testing.T) {
	t.Parallel()

	p := newReadPage(t, true)
	p.answer("pick", 0)
	p.answer("day", 0)
	p.read()
	p.told("every question answered, not confirmed", "")
	time.Sleep(2 * time.Millisecond)
	p.ok(p.s.Confirm("q", p.version))
	p.told("confirmed since the read", "")
	p.read()
	p.told("read", "read")
	p.comment()
	p.told("a comment since", "changed")

	p.publish("", readText)
	p.told("no question left, not read", "")
	p.read()
	p.told("no question left, read", "read")
	p.comment()
	p.told("no question left, a comment since", "changed")
}
