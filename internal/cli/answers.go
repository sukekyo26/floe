package cli

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"floe/internal/ask"
	"floe/internal/daemon"
	"floe/internal/server"
	"floe/internal/usererr"
)

// answersEvery is how often floe answers --wait reads the answers again, and serverGone how long it reads again a
// server that does not answer before it gives up: one being replaced answers again in seconds.
// LIMIT: it polls the server, which has no way to tell a change. Have the server tell the waiting commands if many
// waiting come to weigh on it.
var (
	answersEvery = time.Second
	serverGone   = 30 * time.Second
	// answersRead is how long a read while waiting may take: a server that takes the connection and answers nothing
	// is one gone
	answersRead = 10 * time.Second
)

// defaultAnswersWait is how long floe answers --wait waits without --timeout.
const defaultAnswersWait = 10 * time.Minute

func (a *app) answersCmd() *cobra.Command {
	answersPane := english.Msg("ui_answer_title") + " pane"
	waiting, agentsWait := english.Msg("ui_wait_answers"), english.Msg("ui_wait_answers_wait")
	youTell := english.Msg("ui_wait_answers_tell")
	var wait bool
	var timeout time.Duration
	var replyTo string
	cmd := &cobra.Command{
		Use:   "answers <slug> [words]",
		Short: "Print the questions a page asks and what the reader answered, as JSON",
		Long: `Print, as JSON, the questions of the page slug names, those of its last version, with what the
reader answered each on the management page, writing nothing but that it read the answers it printed,
which the ` + answersPane + ` shows. A question is an item of the part
asks that has an id; question and options are as the data file writes them. answer is null for a
question not answered yet; picked holds the options picked, as written; text holds what the reader
wrote under Another answer, in their own words, "" for none: the answer in place of the options, or of OK, and
beside the options checked of a question with many. A question with no options answered by OK has
the text "OK", except in a stale answer, which is printed as it is kept. query is
there when the reader asked back on the question in place of answering it: text holds their words,
at when, and reply your reply, "" until you reply.

comments are what the reader wrote on places of the page, oldest first: id (c.1, c.2, ...), pointer,
the JSON pointer of the value commented on in the data file, line, its line in the data file of the
last version published (0 when lost), head, the start of the value commented on, text, the reader's
words, at, version, the version commented on, reply, your reply, "" until you reply, stale, true when
the value has changed since (read it at line in your data file), and lost, true when the last version
has the place no more. line is of the file as published: a file changed since may have moved it.
commentable is yes when the page takes comments, redraw when it would once published again or
rebuilt, large when it has too many places, and no for a link or a page published as HTML.

With --reply <id>, it keeps the words given after the slug, in quotes as one argument, as your
reply to what the reader asked back on the question id, or to the comment id (c.1), which the
` + answersPane + ` shows under it, then prints the answers. Words that start with - go after --:
floe answers <slug> --reply <id> -- "- the first point".

confirmed is whether the reader confirmed the answers on the page's last version, with the button
the management page shows once every question not decided is answered, only while
` + waiting + ` is ` + agentsWait + ` in its settings: false otherwise.

With --wait, it reads the answers again each second until the reader confirms them, then prints
them; a page with no question but those decided is printed at once. It waits only while
` + waiting + ` is ` + agentsWait + ` in the management page's settings, and for --timeout at most (10m by
default, 0 for no limit). It ends too once the reader asked back on a question, or wrote a comment,
with no reply yet, which it tells before the answers confirmed and a page of no question.

Exit codes: 0 printed, confirmed with --wait; 1 failed; 2 usage error; 3 --timeout passed before the
answers were confirmed, the answers so far printed; 4 ` + waiting + ` is ` + youTell + `, so the
user tells you when they answered, the answers so far printed; 5 the reader wrote to you on the page
and waits for your reply (a query or a comment with no reply), the answers so far printed. A page of
no question to answer, or confirmed, with no comment left to reply to, is printed at once with 0;
else they are told in that order: 4, then 5, then 0, then 3.

floe answers guide prints how to ask the user questions on a page and read their answers; the page named
guide is read with floe answers -- guide.`,
		Args: usage(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("timeout") && !wait || timeout < 0 {
				return usageOf(usererr.New("cli_answers_timeout"))
			}
			replying := cmd.Flags().Changed("reply")
			if replying != (len(args) == 2) || replying && wait {
				return usageOf(usererr.New("cli_answers_reply"))
			}
			c, err := a.client(cmd.Context(), true)
			if err != nil {
				return err
			}
			slug := args[0]
			got, err := c.answers(cmd.Context(), slug)
			if err != nil {
				return err
			}
			switch {
			case replying:
				got, err = c.replyTo(cmd.Context(), slug, replyTo, args[1], got)
			case wait:
				got, err = a.waitAnswers(cmd.Context(), c, slug, got, timeout)
			}
			if _, ended := errors.AsType[exitError](err); err != nil && !ended {
				return err
			}
			if failed := a.printAnswers(slug, got); failed != nil {
				return failed
			}
			a.tellRead(cmd.Context(), c, slug, got)
			return err
		},
	}
	// LIMIT: guide is read as the command; the page named guide is read after --, as the help says.
	cmd.AddCommand(a.answersGuideCmd())
	cmd.Flags().BoolVar(&wait, "wait", false, "wait until the reader confirms the answers")
	cmd.Flags().DurationVar(&timeout, "timeout", defaultAnswersWait, "how long --wait waits, as 90s or 10m; 0 for none")
	cmd.Flags().StringVar(&replyTo, "reply", "",
		"keep the words after the slug as your reply to what the reader asked back on the question of this id, "+
			"or to the comment of this id")
	return cmd
}

// answers reads the questions of the page slug with their answers.
func (c client) answers(ctx context.Context, slug string) (ask.Page, error) {
	var got ask.Page
	err := c.do(ctx, http.MethodGet, "/api/pages/"+url.PathEscape(slug)+"/answers", nil, &got)
	if notFound(err) {
		return got, usererr.New("store_no_page", slug)
	}
	return got, err
}

// replyTo keeps words as the reply to what the reader asked back on the question id of the page slug, or to its
// comment id, read as got, on its version, and reads the answers again. Not found is told of as no question or comment
// id when got has none of it, else as no page, removed since.
func (c client) replyTo(ctx context.Context, slug, id, words string, got ask.Page) (ask.Page, error) {
	kind, unknown := "/queries/", "cli_answers_no_question"
	known := slices.ContainsFunc(got.Questions, func(q ask.Asked) bool { return q.ID == id })
	if ask.IsCommentID(id) {
		kind, unknown = "/comments/", "cli_answers_no_comment"
		known = slices.ContainsFunc(got.Comments, func(m ask.Comment) bool { return m.ID == id })
	}
	path := "/api/pages/" + url.PathEscape(slug) + kind + url.PathEscape(id) + "/reply"
	err := c.do(ctx, http.MethodPut, path, server.Said{Text: words, Version: got.Version}, nil)
	if notFound(err) {
		if !known {
			return got, usererr.New(unknown, slug, id)
		}
		return got, usererr.New("store_no_page", slug)
	}
	if err != nil {
		return got, err
	}
	return c.answers(ctx, slug)
}

// tellRead tells the server the answers of slug, got, were read, after they are printed, by the mark of them as read,
// so that a change since is told of: one that fails, or takes longer than a read while waiting, is told, and changes
// nothing else, as the answers are printed already.
func (a *app) tellRead(ctx context.Context, c client, slug string, got ask.Page) {
	path := "/api/pages/" + url.PathEscape(slug) + "/answers-read"
	ctx, cancel := context.WithTimeout(ctx, answersRead)
	defer cancel()
	err := c.do(ctx, http.MethodPut, path, server.ReadAnswers{Version: got.Version, Seen: got.Seen}, nil)
	if err != nil {
		a.warn("cli_answers_read_untold", err)
	}
}

// printAnswers prints got as floe answers does, without the words the management page shows, and an answer by OK as
// the text "OK".
func (a *app) printAnswers(slug string, got ask.Page) error {
	got.WaitAnswers, got.Answered, got.Read, got.Seen, got.ReadAt, got.ConfirmedAt = false, false, "", "", "", ""
	for i := range got.Questions {
		q := &got.Questions[i]
		q.Shown = ask.Shown{Question: "", Options: nil}
		// A stale answer is left empty: it may answer the question as it was with options, none of them picked.
		if an := q.Answer; an != nil && !an.Stale && len(q.Options) == 0 && len(an.Picked) == 0 && an.Text == "" {
			okay := *an
			okay.Text = "OK"
			q.Answer = &okay
		}
	}
	b, err := jsonv2.Marshal(struct {
		Slug string `json:"slug"`
		ask.Page
	}{Slug: slug, Page: got}, jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("floe answers: %w", err)
	}
	a.print("%s", b)
	return nil
}

// waitAnswers reads the answers of slug again, got the last read, until the reader confirms them, or none is left to
// answer, and returns the last read: with exitError past timeout (0 for none), once the settings stop agents waiting,
// or once the reader asked back with no reply yet (waitEnd), past the confirming; a comment with no reply ends it as
// waitEnd says before the confirming, and before a page of no question. A server that does not answer is
// read again for serverGone before it is told.
func (a *app) waitAnswers(
	ctx context.Context, c client, slug string, got ask.Page, timeout time.Duration,
) (ask.Page, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var silentSince time.Time
	for {
		if done, err := a.settled(slug, got); done || err != nil {
			return got, err
		}
		notYet := exitError{code: exitNotYet, err: usererr.New("cli_answers_not_yet", timeout, slug)}
		select {
		case <-ctx.Done():
			return got, notYet
		case <-time.After(answersEvery):
		}
		read, cancel := context.WithTimeout(ctx, answersRead)
		now, err := c.answers(read, slug)
		cancel()
		switch {
		case err == nil:
			got, silentSince = now, time.Time{}
		case ctx.Err() != nil:
			return got, notYet
		case !errors.Is(err, context.DeadlineExceeded) && !silent(ctx, c, err):
			return got, err
		case silentSince.IsZero():
			silentSince = time.Now()
		case time.Since(silentSince) >= serverGone:
			return got, usererr.New("cli_answers_no_server", c.base, serverGone)
		}
	}
}

// settled is whether floe answers --wait ends on got, the answers of slug, as they are: confirmed, or of a page of no
// question to answer; or why it ends otherwise (waitEnd), told first while the answers are not, or a comment waits for
// a reply.
func (a *app) settled(slug string, got ask.Page) (bool, error) {
	done := got.Confirmed || !toAnswer(got)
	if !done || unreplied(got) {
		if err := a.waitEnd(slug, got); err != nil {
			return true, err
		}
	}
	return done, nil
}

// silent reports whether err, of a read of c, is of no server of floe answering there: neither an answer nor floe's
// words of one.
func silent(ctx context.Context, c client, err error) bool {
	return !errors.As(err, new(*remoteError)) && !errors.As(err, new(*usererr.Error)) &&
		daemon.Probe(ctx, c.base).State != daemon.Ours
}

// waitEnd is why floe answers --wait ends on got, the answers of slug not confirmed, nil for waiting on: the settings
// no longer have agents wait (exit 4), else the reader asked back or commented with no reply yet (exit 5).
func (a *app) waitEnd(slug string, got ask.Page) error {
	set, err := a.settings()
	if err != nil {
		return err
	}
	if !set.WaitAnswers {
		return exitError{code: exitNotWaiting, err: usererr.New("cli_answers_not_waiting")}
	}
	if askedBack(got) || unreplied(got) {
		return exitError{code: exitAskedBack, err: usererr.New("cli_answers_asked_back", slug)}
	}
	return nil
}

// askedBack reports whether the reader asked back on a question of got, which waits for a reply.
func askedBack(got ask.Page) bool {
	return slices.ContainsFunc(got.Questions, func(q ask.Asked) bool { return q.Query != nil && q.Query.Reply == "" })
}

// unreplied reports whether got has a comment with no reply yet.
func unreplied(got ask.Page) bool {
	return slices.ContainsFunc(got.Comments, func(c ask.Comment) bool { return c.Reply == "" })
}

// toAnswer reports whether got has a question without decided, which the reader may answer and confirm.
func toAnswer(got ask.Page) bool {
	return slices.ContainsFunc(got.Questions, func(q ask.Asked) bool { return q.Decided == "" })
}
