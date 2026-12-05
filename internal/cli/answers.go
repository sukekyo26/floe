package cli

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"

	"floe/internal/ask"
	"floe/internal/usererr"
)

func (a *app) answersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "answers <slug>",
		Short: "Print the questions a page asks and what the reader answered, as JSON",
		Long: `Print, as JSON, the questions of the page slug names, those of its last version, with what the
reader answered each on the management page, and write nothing. A question is an item of the part
asks that has an id; question and options are as the data file writes them. answer is null for a
question not answered yet; picked holds the options picked, as written, none for a question answered
by OK; text holds what the reader wrote under Other, in their own words, "" for none: the answer in
place of the options, or of OK, and beside the options checked of a question with many.`,
		Args: usage(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := a.client(cmd.Context(), true)
			if err != nil {
				return err
			}
			slug := args[0]
			var got ask.Page
			err = c.do(cmd.Context(), http.MethodGet, "/api/pages/"+url.PathEscape(slug)+"/answers", nil, &got)
			if re, ok := errors.AsType[*remoteError](err); ok && re.status == http.StatusNotFound {
				return usererr.New("store_no_page", slug)
			}
			if err != nil {
				return err
			}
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
		},
	}
}
