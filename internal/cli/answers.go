package cli

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/spf13/cobra"

	"floe/internal/ask"
	"floe/internal/daemon"
	"floe/internal/usererr"
)

// answersEvery is how often floe answers --wait reads the answers again, and serverGone how long it reads again a
// server that does not answer before it gives up: one being replaced answers again in seconds.
// LIMIT: it polls the server, which has no way to tell a change. Have the server tell the waiting commands if many
// waiting come to weigh on it.
var (
	answersEvery = time.Second
	serverGone   = 30 * time.Second
)

// defaultAnswersWait is how long floe answers --wait waits without --timeout.
const defaultAnswersWait = 10 * time.Minute

func (a *app) answersCmd() *cobra.Command {
	var wait bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "answers <slug>",
		Short: "Print the questions a page asks and what the reader answered, as JSON",
		Long: `Print, as JSON, the questions of the page slug names, those of its last version, with what the
reader answered each on the management page, and write nothing. A question is an item of the part
asks that has an id; question and options are as the data file writes them. answer is null for a
question not answered yet; picked holds the options picked, as written, none for a question answered
by OK; text holds what the reader wrote under Other, in their own words, "" for none: the answer in
place of the options, or of OK, and beside the options checked of a question with many.

With --wait, it reads the answers again each second until every question without decided has an
answer that is not stale, then prints them. It waits only while the management page's settings
have agents wait for answers, and for --timeout at most (10m by default, 0 for no limit).

Exit codes: 0 answered; 1 failed; 2 usage error; 3 --timeout passed before every question was
answered, the answers so far printed; 4 the settings have the user tell you when they answered, the
answers so far printed.`,
		Args: usage(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("timeout") && !wait || timeout < 0 {
				return usageOf(usererr.New("cli_answers_timeout"))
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
			if wait {
				got, err = a.waitAnswers(cmd.Context(), c, slug, got, timeout)
				if _, ended := errors.AsType[exitError](err); err != nil && !ended {
					return err
				}
			}
			if failed := a.printAnswers(slug, got); failed != nil {
				return failed
			}
			return err
		},
	}
	cmd.Flags().BoolVar(&wait, "wait", false, "wait until every question not decided is answered")
	cmd.Flags().DurationVar(&timeout, "timeout", defaultAnswersWait, "how long --wait waits, as 90s or 10m; 0 for no limit")
	return cmd
}

// answers reads the questions of the page slug with their answers.
func (c client) answers(ctx context.Context, slug string) (ask.Page, error) {
	var got ask.Page
	err := c.do(ctx, http.MethodGet, "/api/pages/"+url.PathEscape(slug)+"/answers", nil, &got)
	if re, ok := errors.AsType[*remoteError](err); ok && re.status == http.StatusNotFound {
		return got, usererr.New("store_no_page", slug)
	}
	return got, err
}

// printAnswers prints got as floe answers does, without the words the management page shows.
func (a *app) printAnswers(slug string, got ask.Page) error {
	for i := range got.Questions {
		got.Questions[i].Shown = ask.Shown{Question: "", Options: nil}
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

// waitAnswers reads the answers of slug again, got the last read, until every question without decided has an answer
// that is not stale, and returns the last read: with exitError past timeout (0 for none) or once the settings stop
// agents waiting. A server that does not answer is read again for serverGone before it is told.
func (a *app) waitAnswers(ctx context.Context, c client, slug string, got ask.Page, timeout time.Duration) (ask.Page, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var silentSince time.Time
	for {
		left := unanswered(got)
		if left == 0 {
			return got, nil
		}
		set, err := a.settings()
		if err != nil {
			return got, err
		}
		if !set.WaitAnswers {
			return got, exitError{code: exitNotWaiting, err: usererr.New("cli_answers_not_waiting")}
		}
		notYet := exitError{code: exitNotYet, err: usererr.New("cli_answers_not_yet", left, timeout, slug)}
		select {
		case <-ctx.Done():
			return got, notYet
		case <-time.After(answersEvery):
		}
		now, err := c.answers(ctx, slug)
		switch {
		case err == nil:
			got, silentSince = now, time.Time{}
		case ctx.Err() != nil:
			return got, notYet
		case errors.As(err, new(*remoteError)) || errors.As(err, new(*usererr.Error)):
			return got, err
		case daemon.Probe(ctx, c.base).State == daemon.Ours:
			return got, err
		case silentSince.IsZero():
			silentSince = time.Now()
		case time.Since(silentSince) >= serverGone:
			return got, usererr.New("cli_answers_no_server", c.base, serverGone)
		}
	}
}

// unanswered is how many questions of got without decided have no answer, or one to the question before it changed.
func unanswered(got ask.Page) int {
	n := 0
	for _, q := range got.Questions {
		if q.Decided == "" && (q.Answer == nil || q.Answer.Stale) {
			n++
		}
	}
	return n
}
