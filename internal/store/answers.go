package store

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"floe/internal/ask"
	"floe/internal/files"
	"floe/internal/usererr"
)

// answersName is the file of a page's answers, in its directory: it goes with the page when it is removed or renamed.
const answersName = "answers.json"

// answers is answers.json: the page it is of (Meta.ID), so that a page that replaced another of its slug reads none
// of the other's, the answers by their question's id, and when the reader confirmed them, nil for not since an answer
// changed.
type answers struct {
	Page      string               `json:"page"`
	Answers   map[string]*ask.Kept `json:"answers"`
	Confirmed *confirmed           `json:"confirmed,omitzero"`
}

// confirmed is the reader's confirming of the answers: on the page's version, which it holds for alone, and when.
type confirmed struct {
	Version int    `json:"version"`
	At      string `json:"at"`
	// Read is when floe answers first read the answers confirmed, "" before
	Read string `json:"read,omitzero"`
}

// readStrict reads b, a file of the store, into v, refusing a key v has no field for, a key twice and keys that differ
// in case alone: a key it does not know would be lost at the next write.
func readStrict(b []byte, v any) error {
	return jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true)) //nolint:wrapcheck // the library's words
}

// answersFile is the answers.json of the page slug; false for a slug that cannot be one.
func (s *Store) answersFile(slug string) (string, bool) {
	dir, ok := s.dir(slug)
	return filepath.Join(dir, answersName), ok
}

// readAnswers reads the answers of the page slug, nil for none. One that holds what no write makes is refused, and
// not written over: it holds the reader's decisions, which a file made again would lose.
func (s *Store) readAnswers(slug string) (*answers, error) {
	file, ok := s.answersFile(slug)
	if !ok {
		return nil, ErrNotFound
	}
	b, _, err := files.Read(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // no answers yet
	}
	if err != nil {
		return nil, usererr.CannotRead(file, err) //nolint:wrapcheck // the system's words, at the file
	}
	broken := func(format string, args ...any) error {
		return usererr.NewAt(file, 0, 0, "store_answers_broken", fmt.Sprintf(format, args...))
	}
	var got *answers
	if err := readStrict(b, &got); err != nil {
		return nil, broken("%s", err.Error())
	}
	if got == nil || got.Answers == nil {
		return nil, broken("it holds null, not the page and its answers")
	}
	if got.Page == "" {
		return nil, broken("it names no page")
	}
	for id, a := range got.Answers {
		if what := unwritable(a); what != "" {
			return nil, broken("the answer to %s has %s", id, what)
		}
	}
	if what := unconfirmable(got.Confirmed); what != "" {
		return nil, broken("confirmed has %s", what)
	}
	return got, nil
}

// unconfirmable says what of a confirming no write may hold, "" for nothing (none among it).
func unconfirmable(c *confirmed) string {
	switch {
	case c == nil:
		return ""
	case c.Version < 1 || timeOf(c.At).IsZero():
		return fmt.Sprintf("the version %d and the time %q", c.Version, c.At)
	case c.Read != "" && timeOf(c.Read).IsZero():
		return fmt.Sprintf("the read time %q", c.Read)
	}
	return ""
}

// unwritable says what of a no write may hold, "" for nothing.
func unwritable(a *ask.Kept) string {
	switch {
	case a == nil:
		return "null, not the answer"
	case a.Picked == nil || a.Asked.Options == nil:
		return "no list of options"
	case timeOf(a.At).IsZero():
		return fmt.Sprintf("the time %q, not one like 2026-01-02T15:04:05Z", a.At)
	case a.Version < 1:
		return fmt.Sprintf("the version %d", a.Version)
	}
	switch ask.Check(a.Asked, a.Picked, a.Text) {
	case ask.Fits:
		return ""
	case ask.TooLong:
		return fmt.Sprintf("words of more than %d characters", ask.TextMax)
	case ask.Untrimmed:
		return "words with blanks before or after them"
	case ask.NotAnOption:
		return "an option picked that its question has not"
	case ask.Twice:
		return "an option picked twice"
	case ask.NotOne:
		return "other than one option picked or the words in place of them, of a question that takes one"
	case ask.NotNone:
		return "an option picked, of a question answered by OK"
	}
	return "what no answer holds"
}

// writeAnswers writes got as the answers of the page slug, or removes the file when it holds none and no confirming.
func (s *Store) writeAnswers(slug string, got *answers) error {
	file, _ := s.answersFile(slug)
	if len(got.Answers) == 0 && got.Confirmed == nil {
		if err := files.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return usererr.CannotWrite(file, err) //nolint:wrapcheck // the system's words, at the file
		}
		return nil
	}
	b, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", answersName, err)
	}
	if err := files.WriteAtomic(file, append(b, '\n'), 0o600, nil); err != nil {
		return usererr.CannotWrite(file, err) //nolint:wrapcheck // the system's words, at the file
	}
	return nil
}

// Answers returns the questions the page slug asks, of its last version, each with its answer: one of another page
// that had the slug is none. Confirmed only while agents wait for answers, as settings.json says (a settings.json that
// cannot be read is refused, rather than read as no confirming), and on that version.
func (s *Store) Answers(slug string) (ask.Page, error) {
	m := s.ReadMeta(slug)
	if m == nil {
		return ask.Page{}, ErrNotFound
	}
	got, err := s.readAnswers(slug)
	if err != nil {
		return ask.Page{}, err
	}
	page := ask.Page{
		Version: m.LastNumber(), Confirmed: false, Read: false, WaitAnswers: false, Answered: false,
		Questions: make([]ask.Asked, 0, len(m.Questions)),
	}
	left, open := unanswered(got, m)
	page.Answered = open && left == ""
	set, err := s.ReadSettings()
	if err != nil {
		return ask.Page{}, err
	}
	page.WaitAnswers = set.WaitAnswers
	page.Confirmed = set.WaitAnswers && got != nil && got.Page == m.ID && got.Confirmed != nil &&
		got.Confirmed.Version == page.Version
	page.Read = page.Confirmed && got.Confirmed.Read != ""
	for _, q := range m.Questions {
		page.Questions = append(page.Questions, ask.Asked{Question: q, Answer: answerOf(got, m, q)})
	}
	return page, nil
}

// unanswered is the first question of the page m left to answer (not decided) that got holds no answer to as it is
// (none, or stale), "" for none; open is whether m has a question left to answer.
func unanswered(got *answers, m *Meta) (string, bool) {
	open := false
	for _, q := range m.Questions {
		if q.Decided != "" {
			continue
		}
		open = true
		if a := answerOf(got, m, q); a == nil || a.Stale {
			return q.ID, true
		}
	}
	return "", open
}

// answerOf is the answer got holds to q of the page m, nil for none.
func answerOf(got *answers, m *Meta, q ask.Question) *ask.Answer {
	if got == nil || got.Page != m.ID {
		return nil
	}
	a, ok := got.Answers[q.ID]
	if !ok {
		return nil
	}
	return &ask.Answer{Picked: a.Picked, Text: a.Text, At: a.At, Version: a.Version, Stale: ask.Stale(a.Asked, q)}
}

// Answer keeps picked, the indexes of the options picked, with text, the words written under Other, trimmed, as the
// answer to the question id of the page slug, on its version version, which must be its last (else Conflict): the
// options are those of that version. It refuses a question decided, and picked with text that is no answer to it
// (ask.Check).
func (s *Store) Answer(slug, id string, picked []int, text string, version int) (ask.Answer, error) {
	text = strings.TrimSpace(text)
	var kept ask.Kept
	err := s.changeAnswers(slug, id, version, func(q ask.Question, got *answers) error {
		texts := make([]string, 0, len(picked))
		for _, i := range picked {
			if len(q.Options) == 0 {
				return usererr.New("answer_pick_none")
			}
			if i < 0 || i >= len(q.Options) {
				return usererr.New("answer_pick_range", i, len(q.Options))
			}
			texts = append(texts, q.Options[i])
		}
		switch ask.Check(q.Words(), texts, text) {
		case ask.Fits, ask.NotAnOption, ask.Untrimmed:
		case ask.TooLong:
			return usererr.New("answer_text_long", utf8.RuneCountInString(text), ask.TextMax)
		case ask.Twice:
			return usererr.New("answer_pick_twice")
		case ask.NotOne:
			return usererr.New("answer_pick_one", ask.Count(texts, text))
		case ask.NotNone:
			return usererr.New("answer_pick_none")
		}
		kept = ask.Kept{Picked: texts, Text: text, At: Now(), Version: version, Asked: q.Words()}
		got.Answers[id] = &kept
		return nil
	})
	if err != nil {
		return ask.Answer{}, err
	}
	return ask.Answer{Picked: kept.Picked, Text: kept.Text, At: kept.At, Version: kept.Version, Stale: false}, nil
}

// Confirm keeps that the reader confirmed the answers of the page slug on its version version, its last (else
// Conflict), while agents wait for answers and once every question left to answer has an answer to it as it is (else
// refused), as Answers tells it. A
// page with no question left to answer (a link's among them) has nothing to confirm: not found, as an answer to a
// question it has not.
func (s *Store) Confirm(slug string, version int) error {
	// A confirming kept as the setting goes off shows again as it comes on: the same version and answers, still given
	set, err := s.ReadSettings()
	if err != nil {
		return err
	}
	if !set.WaitAnswers {
		return usererr.New("answer_not_waiting")
	}
	return s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		left, open := unanswered(got, m)
		if !open {
			return ErrNotFound
		}
		if left != "" {
			return usererr.New("answer_unanswered", left)
		}
		got.Confirmed = &confirmed{Version: version, At: Now(), Read: ""}
		return nil
	})
}

// ConfirmRead keeps that floe answers read the answers of the page slug confirmed on its version version, the first
// time alone. It writes nothing, and answers no mistake, when they are confirmed on no such version: a version
// published or an answer changed since took the confirming away, and nothing is left to tell.
func (s *Store) ConfirmRead(slug string, version int) error {
	err := s.withAnswers(slug, version, func(_ *Meta, got *answers) error {
		if c := got.Confirmed; c != nil && c.Version == version && c.Read == "" {
			c.Read = Now()
		}
		return nil
	})
	if errors.As(err, new(*Conflict)) {
		return nil
	}
	return err
}

// Unanswer removes the answer to the question id of the page slug, as Answer checks it: none is nothing to remove.
func (s *Store) Unanswer(slug, id string, version int) error {
	return s.changeAnswers(slug, id, version, func(_ ask.Question, got *answers) error {
		delete(got.Answers, id)
		return nil
	})
}

// changeAnswers changes, under the lock, the answers of the page slug by change, given its question id, on its
// version version, and takes the confirming away, as the answers confirmed are no more: not found for no question of
// id, refused for a question decided, else as withAnswers.
func (s *Store) changeAnswers(slug, id string, version int, change func(ask.Question, *answers) error) error {
	return s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		at := slices.IndexFunc(m.Questions, func(q ask.Question) bool { return q.ID == id })
		if at < 0 {
			return ErrNotFound
		}
		q := m.Questions[at]
		if q.Decided != "" {
			return usererr.New("answer_decided", id)
		}
		got.Confirmed = nil
		return change(q, got)
	})
}

// withAnswers changes, under the lock, the answers of the page slug by change, on its version version, and writes
// them when change changed them: not found for no page, a Conflict for a version not its last, refused for
// answers.json broken.
func (s *Store) withAnswers(slug string, version int, change func(*Meta, *answers) error) error {
	if _, ok := s.dir(slug); !ok {
		return ErrNotFound
	}
	unlock, err := s.lock(false)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	defer unlock()
	m := s.ReadMeta(slug)
	if m == nil {
		return ErrNotFound
	}
	if last := m.LastNumber(); version != last {
		return conflict(usererr.New("answer_version", slug, version, last))
	}
	got, err := s.readAnswers(slug)
	if err != nil {
		return err
	}
	if got == nil || got.Page != m.ID {
		got = &answers{Page: m.ID, Answers: map[string]*ask.Kept{}, Confirmed: nil}
	}
	before, err := json.Marshal(got)
	if err != nil {
		return fmt.Errorf("encode %s: %w", answersName, err)
	}
	if err = change(m, got); err != nil {
		return err
	}
	// Unchanged, written over by nothing: a change that finds nothing to do is no write
	if after, err := json.Marshal(got); err == nil && bytes.Equal(before, after) {
		return nil
	}
	return s.writeAnswers(slug, got)
}

// keepAnswers removes was, the answers the page slug held before m was saved (nil for none), when m is another page
// than theirs. Those to an id m no longer asks stay, shown nowhere (Answers), for the id written again to bring them
// back. A failure leaves them, which no reader shows, for the next publish to tidy: the page is saved.
// LIMIT: answers.json grows by every id a page has asked and answered; prune them if a page's file grows large.
func (s *Store) keepAnswers(slug string, m *Meta, was *answers) {
	if was == nil || was.Page == m.ID {
		return
	}
	_ = s.writeAnswers(slug, &answers{Page: was.Page, Answers: nil, Confirmed: nil}) //nolint:errcheck // shown nowhere
}
