package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
// of the other's, the answers by their question's id, what the reader asked back in place of answers by their
// question's id (none for none: writeAnswers leaves an empty map out, so that a file without them stays as builds
// before them read it), when the reader confirmed them, nil for not since an answer changed, and floe answers' last
// read of them. A question has an answer or a query, not both.
type answers struct {
	Page      string                `json:"page"`
	Answers   map[string]*ask.Kept  `json:"answers"`
	Queries   map[string]*ask.Query `json:"queries,omitzero"`
	Confirmed *confirmed            `json:"confirmed,omitzero"`
	Read      *read                 `json:"read,omitzero"`
	// Comments are the reader's comments on places of the page, oldest first (none for none, left out as Queries is)
	Comments []*comment `json:"comments,omitzero"`
	// LastComment is the number of the last comment's id given, kept when the comments go, so that an id is not
	// given twice: a reply sent late goes to no later comment
	LastComment int `json:"lastComment,omitzero"`
}

// confirmed is the reader's confirming of the answers: on the page's version, which it holds for alone, and when.
type confirmed struct {
	Version int    `json:"version"`
	At      string `json:"at"`
}

// read is floe answers' read of the answers: on the page's version, which it holds for alone (a publish moves one that
// still holds to the version published, keepRead), when, and the mark of the answers it printed (seenOf), which tells
// whether they changed since.
type read struct {
	Version int    `json:"version"`
	At      string `json:"at"`
	Seen    string `json:"seen"`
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
	for id, q := range got.Queries {
		if what := unaskable(q); what != "" {
			return nil, broken("the query on %s has %s", id, what)
		}
		if _, ok := got.Answers[id]; ok {
			return nil, broken("both an answer to %s and a query on it", id)
		}
	}
	if what := uncommented(got); what != "" {
		return nil, broken("%s", what)
	}
	if what := unkept(got); what != "" {
		return nil, broken("%s", what)
	}
	return got, nil
}

// unkept says what of the confirming and the read of got no write may hold, "" for nothing.
func unkept(got *answers) string {
	if c := got.Confirmed; c != nil && (c.Version < 1 || timeOf(c.At).IsZero()) {
		return fmt.Sprintf("confirmed has the version %d and the time %q", c.Version, c.At)
	}
	if r := got.Read; r != nil && (r.Version < 1 || timeOf(r.At).IsZero() || !isSeen(r.Seen)) {
		return fmt.Sprintf("read has the version %d, the time %q and the mark %q", r.Version, r.At, r.Seen)
	}
	return ""
}

// seenOf is the mark of the answers got holds to the questions of the page m, as floe answers prints them: each
// question's id, its options picked, in their order on the question, and the words written, as kept, or the words
// asked back in place of them. The time and the version an answer was given on are left out, so that one sent again
// the same is no change, and so is the agent's reply, its own words. An answer to the question as it was is marked
// stale, so that the same one given again to the question as it is tells of a change.
func seenOf(got *answers, m *Meta) string {
	type seen struct {
		ID     string   `json:"id"`
		Picked []string `json:"picked"`
		Text   string   `json:"text"`
		// Left out when "", so that the mark of answers without a query is the one builds before queries made, as is
		// stale when false
		Query string `json:"query,omitzero"`
		Stale bool   `json:"stale,omitzero"`
	}
	sum := sha256.New()
	enc := json.NewEncoder(sum)
	for _, q := range m.Questions {
		s := seen{ID: q.ID, Picked: nil, Text: "", Query: "", Stale: false}
		switch a, asked := answerOf(got, m, q), queryOf(got, m, q); {
		case a != nil:
			s.Picked = slices.Clone(a.Picked)
			slices.SortFunc(s.Picked, func(x, y string) int { return slices.Index(q.Options, x) - slices.Index(q.Options, y) })
			s.Text, s.Stale = a.Text, a.Stale
		case asked != nil:
			s.Query = asked.Text
		default:
			continue
		}
		// A hash takes every write, and strings encode
		_ = enc.Encode(s) //nolint:errcheck // as above
	}
	if got != nil && got.Page == m.ID {
		for _, c := range got.Comments {
			_ = enc.Encode(struct { //nolint:errcheck // as above
				Comment string `json:"comment"`
				Text    string `json:"text"`
			}{c.ID, c.Text})
		}
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// noneSeen is the mark of no answer: a read of none is no read, so that answers given after it are told of as usual.
var noneSeen = func() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}()

// isSeen is whether s is a mark seenOf makes.
func isSeen(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && s == strings.ToLower(s)
}

// unwritable says what of a no write may hold, "" for nothing.
func unwritable(a *ask.Kept) string {
	switch {
	case a == nil:
		return "null, not the answer"
	case a.Picked == nil || a.Asked.Options == nil:
		return "no list of options"
	case timeOf(a.At).IsZero():
		return badTime(a.At)
	case a.Version < 1:
		return fmt.Sprintf("the version %d", a.Version)
	}
	switch f := ask.Check(a.Asked, a.Picked, a.Text); f {
	case ask.Fits:
		return ""
	case ask.TooLong, ask.Untrimmed:
		return wordsFault(f)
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

// writeAnswers writes got as the answers of the page slug, or removes the file when it holds none, no query, no
// confirming and no read.
func (s *Store) writeAnswers(slug string, got *answers) error {
	file, _ := s.answersFile(slug)
	if len(got.Queries) == 0 {
		got.Queries = nil // omitzero leaves out nil alone, and a build before queries refuses the key
	}
	if len(got.Comments) == 0 {
		got.Comments = nil // as Queries
	}
	if len(got.Answers) == 0 && got.Queries == nil && got.Confirmed == nil && got.Read == nil && got.Comments == nil &&
		got.LastComment == 0 {
		if err := files.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return usererr.CannotWrite(file, err) //nolint:wrapcheck // the system's words, at the file
		}
		return nil
	}
	return writeJSON(file, answersName, got)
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
		Version: m.LastNumber(), Confirmed: false, ConfirmedAt: "", Read: "", ReadAt: "", Seen: seenOf(got, m),
		WaitAnswers: false, Answered: false,
		Questions: make([]ask.Asked, 0, len(m.Questions)), Comments: nil, Commentable: "",
	}
	// The table is read whole for comments to show alone: floe answers --wait reads the answers each second
	places, commentable, err := s.placesOf(slug, m, got != nil && got.Page == m.ID && len(got.Comments) > 0)
	if err != nil {
		return ask.Page{}, err
	}
	page.Comments, page.Commentable = commentsOf(got, m, places), commentable
	left, open := unanswered(got, m)
	page.Answered = open && left == ""
	set, err := s.ReadSettings()
	if err != nil {
		return ask.Page{}, err
	}
	page.WaitAnswers = set.WaitAnswers
	page.Confirmed = set.WaitAnswers && got != nil && got.Page == m.ID && got.Confirmed != nil &&
		got.Confirmed.Version == page.Version
	page.Read = readOf(got, m.ID, page, open)
	if page.Confirmed {
		page.ConfirmedAt = got.Confirmed.At
	}
	if page.Read != "" {
		page.ReadAt = got.Read.At
	}
	for _, q := range m.Questions {
		asked := ask.Asked{Question: q, Answer: answerOf(got, m, q), Query: queryOf(got, m, q)}
		page.Questions = append(page.Questions, asked)
	}
	return page, nil
}

// readOf is what the management page tells of floe answers' read of the answers of page, of the id id, got holding
// them: "read" when it read them as they are, "changed" when they changed since, "" for no read of this page on its
// version, or of none.
// While agents wait for answers and the page has a question left to answer (open), it tells of a read of the answers
// confirmed alone, after the confirming: an answer changed since takes the confirming away, so that what changed is a
// comment. With none left to answer there is nothing to confirm, and a read is told of as while the user tells agents.
func readOf(got *answers, id string, page ask.Page, open bool) string {
	if got == nil || got.Page != id || got.Read == nil || got.Read.Version != page.Version || got.Read.Seen == noneSeen {
		return ""
	}
	if page.WaitAnswers && open && (!page.Confirmed || timeOf(got.Read.At).Before(timeOf(got.Confirmed.At))) {
		return ""
	}
	if got.Read.Seen == page.Seen {
		return ask.Read
	}
	return ask.Changed
}

// keepRead moves floe answers' read of got to what got holds now on the page m, its time as it was, when it read what
// was there before the change: seen, the mark of it, on the page prev, and m shows nothing written that prev did not.
// A read of less stays, and no longer holds.
func keepRead(got *answers, prev *Meta, seen string, m *Meta) {
	if r := got.Read; r != nil && r.Version == prev.LastNumber() && r.Seen == seen && !showsMore(got, prev, m) {
		got.Read = &read{Version: m.LastNumber(), At: r.At, Seen: seenOf(got, m)}
	}
}

// showsMore is whether the page m shows an answer or a query got holds that the page prev did not, its question asked
// again or no longer decided, or shows as one to the question as it is an answer that was stale on prev.
func showsMore(got *answers, prev, m *Meta) bool {
	stale := map[string]bool{}
	for _, q := range prev.Questions {
		if a := answerOf(got, prev, q); a != nil || queryOf(got, prev, q) != nil {
			stale[q.ID] = a != nil && a.Stale
		}
	}
	return slices.ContainsFunc(m.Questions, func(q ask.Question) bool {
		a := answerOf(got, m, q)
		if a == nil && queryOf(got, m, q) == nil {
			return false
		}
		was, shown := stale[q.ID]
		return !shown || was && !a.Stale
	})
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
	answer := a.Answer(ask.Stale(a.Asked, q))
	return &answer
}

// queryOf is what got holds the reader asked back on q of the page m, nil for nothing, or for q decided, which asks
// nothing more.
func queryOf(got *answers, m *Meta, q ask.Question) *ask.Query {
	if got == nil || got.Page != m.ID || q.Decided != "" {
		return nil
	}
	asked, ok := got.Queries[q.ID]
	if !ok {
		return nil
	}
	c := *asked
	return &c
}

// unaskable says what of q no write may hold, "" for nothing.
func unaskable(q *ask.Query) string {
	switch {
	case q == nil:
		return "null, not the query"
	case q.Text == "":
		return "no words"
	case timeOf(q.At).IsZero():
		return badTime(q.At)
	}
	for _, words := range []string{q.Text, q.Reply} {
		if f := ask.CheckText(words); f == ask.TooLong || f == ask.Untrimmed {
			return wordsFault(f)
		}
	}
	return ""
}

// wordsOf is text trimmed, refused when it is none or too long, as words of a query or a reply.
func wordsOf(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", usererr.New("answer_words_none")
	}
	if n := utf8.RuneCountInString(text); n > ask.TextMax {
		return "", usererr.New("answer_text_long", n, ask.TextMax)
	}
	return text, nil
}

// Query keeps text, trimmed, as what the reader asks back on the question id of the page slug, on its version
// version, its last, in place of an answer to it, which it removes, as it does a query before it and its reply. As
// Answer, it takes the confirming away and refuses a question decided.
func (s *Store) Query(slug, id, text string, version int) (ask.Query, error) {
	text, err := wordsOf(text)
	if err != nil {
		return ask.Query{}, err
	}
	kept := ask.Query{Text: text, At: Now(), Reply: ""}
	err = s.changeAnswers(slug, id, version, func(_ ask.Question, got *answers) error {
		delete(got.Answers, id)
		if got.Queries == nil {
			got.Queries = map[string]*ask.Query{}
		}
		got.Queries[id] = &kept
		return nil
	})
	if err != nil {
		return ask.Query{}, err
	}
	return kept, nil
}

// Unquery removes the query on the question id of the page slug, as Unanswer removes an answer: none is nothing to
// remove, and leaves the confirming.
func (s *Store) Unquery(slug, id string, version int) error {
	return s.changeAnswers(slug, id, version, func(_ ask.Question, got *answers) error {
		delete(got.Queries, id)
		return nil
	})
}

// Reply keeps text, trimmed, as the agent's reply to the query on the question id of the page slug, on its version
// version, its last, in place of a reply before it. It changes no answer, so it leaves the confirming and the read
// as they are; it refuses a question decided, and one the reader has not asked back on.
// LIMIT: a reply goes to the query there when it is written, though the reader asked again since the agent read the
// one it replies to; the pane shows the two together. Have --reply send the query's time if that misleads.
func (s *Store) Reply(slug, id, text string, version int) (ask.Query, error) {
	text, err := wordsOf(text)
	if err != nil {
		return ask.Query{}, err
	}
	var kept ask.Query
	if err := s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		if _, err := openQuestion(m, id); err != nil {
			return err
		}
		asked := got.Queries[id]
		if asked == nil {
			return usererr.New("answer_no_query", id, slug)
		}
		asked.Reply = text
		kept = *asked
		return nil
	}); err != nil {
		return ask.Query{}, err
	}
	return kept, nil
}

// Answer keeps picked, the indexes of the options picked, with text, the words written under Another answer, trimmed,
// as the answer to the question id of the page slug, on its version version, which must be its last (else Conflict):
// the options are those of that version. It removes a query on the question with its reply. It refuses a question
// decided, and picked with text that is no answer to it (ask.Check).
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
		delete(got.Queries, id)
		return nil
	})
	if err != nil {
		return ask.Answer{}, err
	}
	return kept.Answer(false), nil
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
		got.Confirmed = &confirmed{Version: version, At: Now()}
		return nil
	})
}

// ReadBy keeps that floe answers read the answers of the page slug on its version version, seen their mark as it
// printed them (Answers' Seen), so that a change between its read and this is told of. The same read again keeps
// the first's time, but for one before a confirming, which the confirming is read after. A version not the last
// writes nothing, and answers no mistake: one published since takes the read away, and nothing is left to tell.
func (s *Store) ReadBy(slug string, version int, seen string) error {
	if !isSeen(seen) {
		return usererr.New("answer_seen")
	}
	err := s.withAnswers(slug, version, func(_ *Meta, got *answers) error {
		// LIMIT: a read GET before a confirming and kept after it counts as after it, as does an older mark of two
		// floe answers run side by side; the answers are the same, so it stays until the read carries its GET's time.
		r, c := got.Read, got.Confirmed
		if r == nil && seen == noneSeen {
			return nil // a read of none, with none before it, keeps nothing to tell
		}
		if r == nil || r.Version != version || r.Seen != seen || c != nil && timeOf(r.At).Before(timeOf(c.At)) {
			got.Read = &read{Version: version, At: Now(), Seen: seen}
		}
		return nil
	})
	if errors.As(err, new(*Conflict)) {
		return nil
	}
	return err
}

// Unanswer removes the answer to the question id of the page slug, as Answer checks it: none is nothing to remove,
// and leaves the confirming.
func (s *Store) Unanswer(slug, id string, version int) error {
	return s.changeAnswers(slug, id, version, func(_ ask.Question, got *answers) error {
		delete(got.Answers, id)
		return nil
	})
}

// changeAnswers changes, under the lock, the answers of the page slug by change, given its question id, on its
// version version, and takes the confirming away when change changed them, as the answers confirmed are no more: not
// found for no question of id, refused for a question decided, else as withAnswers.
func (s *Store) changeAnswers(slug, id string, version int, change func(ask.Question, *answers) error) error {
	return s.withAnswers(slug, version, func(m *Meta, got *answers) error {
		q, err := openQuestion(m, id)
		if err != nil {
			return err
		}
		before, err := encodeAnswers(got)
		if err != nil {
			return err
		}
		if err = change(q, got); err != nil {
			return err
		}
		if !sameAnswers(before, got) {
			got.Confirmed = nil
		}
		return nil
	})
}

// withAnswers changes, under the lock, the answers of the page slug by change, on its version version, and writes
// them when change changed them: not found for no page, a Conflict for a version not its last, refused for
// answers.json broken.
func (s *Store) withAnswers(slug string, version int, change func(*Meta, *answers) error) error {
	return s.changeOn(slug, version, "answer_version", change)
}

// withComments is withAnswers for the comments, its Conflict in their words.
func (s *Store) withComments(slug string, version int, change func(*Meta, *answers) error) error {
	return s.changeOn(slug, version, "comment_version", change)
}

// changeOn is withAnswers, a version not the last told by the key stale.
func (s *Store) changeOn(slug string, version int, stale string, change func(*Meta, *answers) error) error {
	if _, ok := s.dir(slug); !ok {
		return ErrNotFound
	}
	unlock, err := s.lockPage()
	if err != nil {
		return err
	}
	defer unlock()
	m := s.ReadMeta(slug)
	if m == nil {
		return ErrNotFound
	}
	if last := m.LastNumber(); version != last {
		return conflict(usererr.New(stale, slug, version, last))
	}
	got, err := s.readAnswers(slug)
	if err != nil {
		return err
	}
	if got == nil || got.Page != m.ID {
		last := 0
		if got != nil {
			last = got.LastComment
		}
		got = &answers{
			Page: m.ID, Answers: map[string]*ask.Kept{}, Queries: nil, Confirmed: nil, Read: nil, Comments: nil,
			LastComment: last,
		}
	}
	before, err := encodeAnswers(got)
	if err != nil {
		return err
	}
	if err = change(m, got); err != nil {
		return err
	}
	// Unchanged, written over by nothing: a change that finds nothing to do is no write
	if sameAnswers(before, got) {
		return nil
	}
	return s.writeAnswers(slug, got)
}

// encodeAnswers is got as JSON, for sameAnswers to tell a change of it.
func encodeAnswers(got *answers) ([]byte, error) {
	b, err := json.Marshal(got)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", answersName, err)
	}
	return b, nil
}

// sameAnswers says whether got is as before, its encodeAnswers; one that does not encode is not.
func sameAnswers(before []byte, got *answers) bool {
	after, err := encodeAnswers(got)
	return err == nil && bytes.Equal(before, after)
}

// keepAnswers removes was, the answers the page slug held before m was saved (nil for none), when m is another page
// than theirs, but for the number of the last comment's id; else moves its comments from before, the places of the
// version before, to now, those of m's (moveComments), and floe answers' read of them on prev, the page before the
// save, to m (keepRead): a publish changes nothing the reader wrote, but may show again what prev did not. Those to an
// id m no longer asks stay, shown nowhere (Answers), for the id written again to bring them back. A failure leaves
// them, which no reader shows, for the next publish to tidy: the page is saved.
// LIMIT: answers.json grows by every id a page has asked and answered; prune them if a page's file grows large.
func (s *Store) keepAnswers(
	slug string, prev, m *Meta, was *answers, before map[string]ask.Spot, now []ask.Spot,
) {
	if was == nil {
		return
	}
	if was.Page == m.ID {
		moved, err := encodeAnswers(was)
		if err != nil {
			return
		}
		moveComments(was, before, now)
		if prev != nil {
			keepRead(was, prev, seenOf(was, prev), m)
		}
		if !sameAnswers(moved, was) {
			_ = s.writeAnswers(slug, was) //nolint:errcheck // as above
		}
		return
	}
	gone := &answers{
		Page: was.Page, Answers: map[string]*ask.Kept{}, Queries: nil, Confirmed: nil, Read: nil, Comments: nil,
		LastComment: was.LastComment,
	}
	_ = s.writeAnswers(slug, gone) //nolint:errcheck // shown nowhere
}

// openQuestion is the question id of m, one not decided: not found for none, refused for one decided.
func openQuestion(m *Meta, id string) (ask.Question, error) {
	at := slices.IndexFunc(m.Questions, func(q ask.Question) bool { return q.ID == id })
	if at < 0 {
		return ask.Question{}, ErrNotFound
	}
	if m.Questions[at].Decided != "" {
		return ask.Question{}, usererr.New("answer_decided", id)
	}
	return m.Questions[at], nil
}

// wordsFault says what of words written f, TooLong or Untrimmed, finds, as a file no write may hold.
func wordsFault(f ask.Fault) string {
	if f == ask.TooLong {
		return fmt.Sprintf("words of more than %d characters", ask.TextMax)
	}
	return "words with blanks before or after them"
}
