package cli

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"floe/internal/daemon"
	"floe/internal/dirs"
	"floe/internal/files"
	"floe/internal/project"
	"floe/internal/publish"
	"floe/internal/server"
	"floe/internal/store"
	"floe/internal/usererr"
)

func (a *app) publishCmd() *cobra.Command {
	var opts store.Options
	var link bool
	var slug, title, description, theme string
	cmd := &cobra.Command{
		Use:   "publish <data.yaml> | --link <file.html|folder>",
		Short: "Store a page drawn from a data file (or --link an HTML file or a folder in place) and print its URL",
		Long: `Draw a page from a data file (.yaml, .yml) with the template it names (template: report),
store it as drawn and print its URL. A page is its data file's: publishing the same file again, from any
directory (a file is named by its repository and its path from the repository's root, else by its real
path), overwrites it and keeps the page's project, unless --move-project, and the slug of another file's
page is refused unless --force, which drops its history (versions, pinned title, tags, favourite, task). A
new page is in the project of the directory floe publish runs in: its git repository's name (origin's, else
the repository's directory), else the directory's name. floe publish says it on stderr after the URL
(page in project floe, or page in no project) when the page is new or its project changed.
--move-project puts the page in the project of the directory floe publish runs in, though it is in
another (not with --link, nor where there is no project): publish again with it from the repository the
page is about, to mend a page that went into the wrong project. A page renamed on the management page is
its file's still: publishing that file again without --slug writes to its new slug. A page is in the
language its data names (lang:), and in the theme its data names (theme:, else default), unless --theme
names another. A new slug is also opened in the browser ($BROWSER, else open on macOS, the default
browser on Windows, wslview or xdg-open). The page stays as it was drawn: floe rebuild draws the stored
pages again with the templates of now. The warnings of the page drawn, advice on a better way to write
it, are printed as file:line:column: warning: message.

--link registers a file in place instead of storing a page. An HTML file is shown as it is, and the
files under its directory are served for its relative references. A data file is drawn each time
its page is opened, and saving it, a template, part or theme of one's own, or fetching icons
reloads the open tab; saving an image it shows does not. A folder is listed on the management page,
a directory at a time as it is opened, with the HTML files under it (none under a name starting with
a dot), each shown as a linked HTML file is. A link is in the project of its file's directory (for
a folder, the folder itself), not of where floe publish runs, and is told so as a page is. The same slug for another
file is refused unless --force. A page and a link cannot take each other's slug, even with --force: floe rm it first.`,
		Args: usage(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			for name, to := range map[string]**string{
				"slug": &opts.Slug, "title": &opts.Title, "description": &opts.Description, "theme": &opts.Theme,
			} {
				if flags.Changed(name) {
					v, _ := flags.GetString(name) //nolint:errcheck // a flag of the command, a string
					*to = &v
				}
			}
			return a.publish(cmd.Context(), args[0], link, opts)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&link, "link", false,
		"register the file or folder in place: HTML shown as it is, a data file drawn when opened, a folder's HTML listed")
	f.StringVar(&slug, "slug", "", "the URL name (default: the slug of the file's own page, else from the file name; "+
		"a linked index.html takes its directory's name, a folder its project and place)")
	f.StringVar(&title, "title", "",
		"the title in the list (default: the data file's title:, or a link's <title> or <h1>)")
	f.StringVar(&description, "description", "", "a description shown in the list")
	f.StringVar(&theme, "theme", "",
		"the theme to draw with: its palette and the parts' shape (default: the data file's theme:, else default)")
	f.BoolVar(&opts.MoveProject, "move-project", false, "put the page in the project of the directory floe runs in, "+
		"though it is in another; a page keeps its project otherwise (not with --link, nor where there is no project)")
	cmd.MarkFlagsMutuallyExclusive("link", "move-project")
	f.BoolVar(&opts.Force, "force", false, "replace another file's page, or a link to "+
		"another file, keeping nothing of the old one, not even a page's earlier versions; without --slug, only when "+
		"the file has no page of its own")
	return cmd
}

// publish checks what it can without the server, makes sure the server runs, then has it check and
// save the page, so that a failed publish leaves nothing in the store.
func (a *app) publish(ctx context.Context, file string, link bool, opts store.Options) error {
	// Checked as the server checks, to be refused before it starts, and sent so, as the slug names the URL.
	opts, err := publish.Accept(file, link, opts)
	p := a.arg(file, place{name: "argument 1", wants: "cli_wants_publish"})
	// An empty data file is publish.Accept's to refuse; told again here, it would be told twice, in other words.
	if p.err != nil && (link || file != "") {
		err = usererr.Collect(err, p.err)
	}
	up, b, sentErr := a.sent(ctx, p, link, opts)
	var saved server.Saved
	if err = usererr.Collect(err, sentErr); err == nil {
		if link {
			saved, err = a.publishLink(ctx, b)
		} else {
			saved, err = a.publishData(ctx, p, up, b)
		}
	}
	if err != nil {
		return err //nolint:wrapcheck // usererrs for the user as they are
	}
	a.told = append(a.told, saved.Warnings...)
	port, err := a.port()
	if err != nil {
		return err
	}
	a.tellSaved(ctx, pageURL(daemon.Base(port), saved.Slug), saved)
	return nil
}

// pageURL is the URL of the page slug on the server at base.
func pageURL(base, slug string) string {
	return base + "/a/" + slug + "/"
}

// tellSaved prints the URL u of the page saved, and what a publish tells of it: that it replaced one, and the
// project it is in.
func (a *app) tellSaved(ctx context.Context, u string, saved server.Saved) {
	// A republish does not open another tab; the open one reloads itself.
	if saved.Prev == nil {
		daemon.OpenBrowser(ctx, a.getenv("BROWSER"), u)
	}
	a.print("%s", u)
	if saved.Prev != nil {
		a.noticeUpdate(saved)
	}
	// The project is set when the page is new, replaces another file's, had none, or is moved: by the directory floe
	// publish runs in for a data file's page, by its file's directory for a link. Told after the URL, as the update is.
	switch {
	case saved.OffTask != "":
		// a page's task is of its project: moved, it was taken off it, a link's too
		a.warn("cli_page_off_task", store.Project(saved.TaskProject), saved.OffTask)
	case saved.Prev == nil || saved.Prev.TaskProject != saved.TaskProject:
		a.warn("cli_page_project", store.Project(saved.TaskProject))
	}
}

// sent is what a publish of p sends, with opts publish.Accept returned: the link, or the data file with what it reads
// (up), encoded once, as it will be sent. Its mistakes are told together: a file that cannot be read, and a text no
// UTF-8, where it was given, as encode tells it. A file is read (git asked for its project) only when p resolved to a
// data file or a link whose own name is UTF-8.
func (a *app) sent(ctx context.Context, p arg, link bool, opts store.Options) (server.Upload, jsontext.Value, error) {
	// publish.Accept refuses a slug that is not ASCII, so a slug no UTF-8 is not told again.
	if opts.Slug != nil && !utf8.ValidString(*opts.Slug) {
		opts.Slug = nil
	}
	readable := p.err == nil && utf8.ValidString(p.name) && (link || files.IsDataFile(p.name))
	at := sentAt
	var body any
	var up server.Upload
	var err error
	if link {
		// The path sent is under the working directory: a name of UTF-8 has it in the directory.
		if readable {
			at = maps.Clone(sentAt)
			at["/path"] = "the working directory"
		}
		body = server.Link{
			Path: p.abs, Slug: opts.Slug, Title: opts.Title, Description: opts.Description, Theme: opts.Theme,
			Force: opts.Force,
		}
		// The server reads a link, as it draws it.
		if _, statErr := files.Stat(p.abs); readable && statErr != nil {
			err = usererr.CannotRead(p.name, statErr)
		}
	} else {
		up = server.Upload{
			File: p.name, Source: nil, Images: nil, Project: "", Repo: "", Place: "", Slug: opts.Slug, Title: opts.Title,
			Description: opts.Description, Theme: opts.Theme, Force: opts.Force, MoveProject: opts.MoveProject,
		}
		if p.err == nil && files.IsDataFile(p.name) {
			up.Project = project.Name(ctx, a.env.Dir)
		}
		if readable {
			up.Source, err = p.read()
			// Placed once read, so that a file not there is told once, by the read.
			if err == nil {
				up.Repo, up.Place = project.Place(ctx, p.abs)
			}
		}
		body = up
	}
	b, bad := encode(body, at)
	return up, b, usererr.Collect(err, bad)
}

// publishLink sends the link b, which sent encoded.
func (a *app) publishLink(ctx context.Context, b jsontext.Value) (server.Saved, error) {
	var saved server.Saved
	c, err := a.client(ctx, false)
	if err != nil {
		return saved, err
	}
	err = c.do(ctx, http.MethodPost, pagesPath, b, &saved)
	return saved, err
}

// publishData sends the data file p, up as sent encoded it in b. The images the server asks for are read under the data
// file's directory and sent with it again, once.
func (a *app) publishData(ctx context.Context, p arg, up server.Upload, b jsontext.Value) (server.Saved, error) {
	var saved server.Saved
	c, err := a.client(ctx, false)
	if err != nil {
		return saved, err
	}
	const path = pagesPath + "/data"
	err = c.do(ctx, http.MethodPost, path, b, &saved)
	if re, ok := errors.AsType[*remoteError](err); ok && re.status == http.StatusUnprocessableEntity {
		var need server.ImagesNeeded
		if err = json.Unmarshal(re.body, &need); err != nil {
			return saved, fmt.Errorf("read the images the server asks for: %w", err)
		}
		if up.Images, err = readImages(dirs.Dir(p.abs), p.name, need.Images); err != nil {
			return saved, err
		}
		// Sent with its images, it is not asked again: a second ask is floe's failure, as a remoteError.
		err = c.do(ctx, http.MethodPost, path, up, &saved)
	}
	return saved, err
}

// noticeUpdate says that a page was overwritten, so that reusing a slug for another page (say "plan")
// does not go unnoticed. A link without a pinned title has no title of its own to compare.
func (a *app) noticeUpdate(saved server.Saved) {
	prev := saved.Prev
	if prev.Title == "" {
		a.warn("cli_updated", saved.Slug, localTime(prev.UpdatedAt))
		return
	}
	a.warn("cli_updated_titled", saved.Slug, localTime(prev.UpdatedAt), prev.Title)
	// Another file is refused before, but over a page that kept no file yet (store's LIMIT), so this tells the same file
	// of another title. LIMIT: the titles of the list are compared, so the same file republished with its title pinned on
	// the management page is told nothing.
	if saved.Title != prev.Title {
		a.warn("cli_title_changed", prev.Title, saved.Title)
	}
}

// warn prints the catalog message key to stderr.
func (a *app) warn(key string, args ...any) {
	_, _ = fmt.Fprintln(a.env.Stderr, english.Msg(key, args...)) //nolint:errcheck // nowhere left to report
}

func localTime(iso string) string {
	t, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		return iso
	}
	return t.Local().Format("2006-01-02 15:04")
}

func (a *app) listCmd() *cobra.Command {
	var archived bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pages, newest first (updated, slug, title, linked path; tab-separated), archived ones left out",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client(cmd.Context(), true)
			if err != nil {
				return err
			}
			var list []store.Listed
			if err = c.do(cmd.Context(), http.MethodGet, pagesPath, nil, &list); err != nil {
				return err
			}
			for _, l := range list {
				if l.Archived && !archived {
					continue
				}
				row := fmt.Sprintf("%s\t%s\t%s\t%s", localTime(l.UpdatedAt), l.Slug, l.Title, l.Path)
				if archived {
					mark := ""
					if l.Archived {
						mark = "archived"
					}
					row += "\t" + mark
				}
				a.print("%s", row)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&archived, "archived", false, "list archived pages too, with a fifth column: archived, or empty")
	return cmd
}

func (a *app) rmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <slug>...",
		Short: "Delete pages in order, stopping at the first failure (a linked file itself is left alone)",
		Args:  usage(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.eachPage(cmd, args, http.MethodDelete, nil, nil)
		},
	}
}

func (a *app) archiveCmd() *cobra.Command {
	var undo bool
	cmd := &cobra.Command{
		Use:   "archive <slug>...",
		Short: "Archive pages in order, stopping at the first failure: off the lists, still served (--undo gives them back)",
		Args:  usage(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			archived := !undo
			body := server.Edit{
				Title: nil, Description: nil, Project: nil, Slug: nil, Favorite: nil, Archived: &archived, Tags: nil,
			}
			return a.eachPage(cmd, args, http.MethodPatch, body, nil)
		},
	}
	cmd.Flags().BoolVar(&undo, "undo", false, "give the pages back to the list")
	return cmd
}

func (a *app) tagCmd() *cobra.Command {
	var add, remove []string
	cmd := &cobra.Command{
		Use:   "tag <slug>... --add <name> --remove <name>",
		Short: "Add tags to pages and remove tags from them, in order, stopping at the first failure",
		Long: `Add tags to pages and remove tags from them, in order, stopping at the first failure. A name is taken
as written, trimmed, commas and all; one on a page already is kept once. The names given to --remove
are taken off first, then those given to --add are put on, so a name given to both stays on the page.`,
		Args: usage(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := server.Edit{
				Title: nil, Description: nil, Project: nil, Slug: nil, Favorite: nil, Archived: nil,
				Tags: &store.TagsEdit{Add: add, Remove: remove},
			}
			return a.eachPage(cmd, args, http.MethodPatch, body, nil)
		},
	}
	cmd.Flags().StringArrayVar(&add, "add", nil, "a tag to put on the pages; give it again for more")
	cmd.Flags().StringArrayVar(&remove, "remove", nil, "a tag to take off the pages; give it again for more")
	cmd.MarkFlagsOneRequired("add", "remove")
	return cmd
}

// eachPage sends method with body to each page of slugs in order, stopping at the first failure, a page not there
// told by its slug; done, when given, is called with each answer as the page is written.
// done reads the answer of PATCH /api/pages/{slug} (store.Edited) alone: give it with that method only.
func (a *app) eachPage(cmd *cobra.Command, slugs []string, method string, body any, done func(store.Edited)) error {
	var sent any
	if body != nil {
		v, err := encodeSent(body)
		if err != nil {
			return err
		}
		sent = v
	}
	c, err := a.client(cmd.Context(), true)
	if err != nil {
		return err
	}
	for _, slug := range slugs {
		var got store.Edited
		var out any
		if done != nil {
			out = &got
		}
		err = c.do(cmd.Context(), method, pagesPath+"/"+url.PathEscape(slug), sent, out)
		if re, ok := errors.AsType[*remoteError](err); ok && re.status == http.StatusNotFound {
			return usererr.New("store_no_page", slug)
		}
		if err != nil {
			return err
		}
		if done != nil {
			done(got)
		}
	}
	return nil
}

func (a *app) rebuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rebuild",
		Short: "Draw every stored page again with the templates, parts and themes of now",
		Long: `Have the server draw every stored page again from the copy of its data file and images, with
its templates, parts and themes of now, and keep the page where it changed, or where its stored
page is gone. A page that no longer draws keeps the page it had, and its mistakes are told. Linked
files are drawn each time they are opened, and are left alone.

The URL of each page that changed is printed, a line each, and then on stderr how many pages were
drawn again: changed, the same, and kept the page they had for their mistakes. A page's version and
the time floe info and floe list print are those of its last publish, which rebuild leaves.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := a.client(cmd.Context(), false)
			if err != nil {
				return err
			}
			var got server.Rebuilt
			err = c.do(cmd.Context(), http.MethodPost, "/api/rebuild", struct{}{}, &got)
			if e, refused := errors.AsType[*remoteError](err); refused {
				// Its mistakes come with what the pages came to, when it drew any.
				if json.Unmarshal(e.body, &got) != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			if got.Rebuilt == nil {
				return err
			}
			for _, slug := range got.Changed {
				a.print("%s", pageURL(c.base, slug))
			}
			drawn := len(got.Changed) + got.Same + got.Kept
			if got.Kept == 0 {
				a.warn("cli_rebuild_drawn", drawn, len(got.Changed), got.Same)
			} else {
				a.warn("cli_rebuild_kept", drawn, len(got.Changed), got.Same, got.Kept)
			}
			return err
		},
	}
}
