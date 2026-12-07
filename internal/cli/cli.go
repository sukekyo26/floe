// Package cli builds and runs the floe command tree.
package cli

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"floe/internal/i18n"
	"floe/internal/licenses"
	"floe/internal/usererr"
	"floe/internal/version"
)

// Exit codes.
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
	// floe answers --wait ended before the user confirmed the answers: past --timeout, Waiting for answers is You tell,
	// or the reader wrote to the agent on the page and waits for its reply
	exitNotYet     = 3
	exitNotWaiting = 4
	exitAskedBack  = 5
)

// Env is what floe takes from its process.
type Env struct {
	Stdin  io.Reader // what floe __draw reads; nil for none
	Stdout io.Writer
	Stderr io.Writer
	Dir    string                  // the working directory a relative path is under; "" when it cannot be read
	Getenv func(key string) string // the environment; nil for none
	// Exit ends the process with a code. When set, the commands that draw watch the process's memory (guard), as
	// the process is floe's own: nil, as in a test that runs floe in its process, watches none.
	Exit func(code int)
}

// usageError is a command line floe cannot read, or that lacks what it needs (exit 2).
type usageError struct {
	err *usererr.Error
}

func (e usageError) Error() string {
	return e.err.Error()
}

func (e usageError) Unwrap() error {
	return e.err
}

// exitError is a command's end with an exit code of its own, err told as any mistake is.
type exitError struct {
	code int
	err  *usererr.Error
}

func (e exitError) Error() string {
	return e.err.Error()
}

func (e exitError) Unwrap() error {
	return e.err
}

// usageOf is the usage error of err, cobra's words for a command line it cannot read, with where to look.
func usageOf(err error) usageError {
	return usageError{err: usererr.LibraryWith("cli_usage", err)}
}

// Run executes floe with args and returns the process exit code. The exit code is decided here only.
func Run(args []string, env Env) int {
	out := &written{w: env.Stdout, err: nil}
	root, a := newRoot(env, out)
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(env.Stderr)
	err := readable(env, args)
	if err == nil {
		err = root.Execute()
	}
	a.repo.close()
	if err == nil && out.err != nil {
		err = out.err
	}
	// SilenceErrors leaves printing to this single boundary, which tells err in English, and the warnings of the
	// pages drawn after its mistakes; after floe's failure, none. Warn is called once, so that a warning of a
	// file given twice is told once.
	r := usererr.Report{Mistakes: nil, Failure: "", Warnings: nil}
	if err != nil {
		r = usererr.Tell(english, err)
	}
	if r.Failure == "" {
		// A refusal of the server may carry the warnings of the page it drew.
		r.Warnings = slices.Concat(r.Warnings, usererr.Warn(english, a.warnings), a.told)
	}
	if err == nil {
		if len(r.Warnings) > 0 {
			_, _ = fmt.Fprintln(env.Stderr, r.Render(named)) //nolint:errcheck // nowhere left to report
		}
		return exitOK
	}
	_, _ = fmt.Fprintln(env.Stderr, r.Render(named)) //nolint:errcheck // nowhere left to report
	if errors.As(err, new(usageError)) {
		return exitUsage
	}
	if e, ok := errors.AsType[exitError](err); ok {
		return e.code
	}
	return exitFail
}

// written is a writer that keeps the first error of writing to w, which cobra's help does not return.
type written struct {
	w   io.Writer
	err error
}

func (o *written) Write(p []byte) (int, error) {
	n, err := o.w.Write(p)
	if err != nil && o.err == nil {
		o.err = err
	}
	return n, err //nolint:wrapcheck // kept as it is, for Run to tell
}

// flagGroups refuses flags given together that the command's groups do not take, as a usage error: every command's
// PreRunE (newRoot puts it), so that cobra answers --help first, and asks before its own asking, which is unmarked as
// a usage error.
var flagGroups = usage(func(cmd *cobra.Command, _ []string) error { return cmd.ValidateFlagGroups() })

// usage marks the errors of an argument validator as usage errors, once.
func usage(validate cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		err := validate(cmd, args)
		if err == nil || errors.As(err, new(usageError)) {
			return err
		}
		return usageOf(err)
	}
}

// english is the language of the command line, whatever the environment's: an agent reads it.
// LIMIT: the help's Long texts are wrapped by hand around names taken from it; a name made longer or shorter moves its
// line's end. Wrap the paragraph again when a line comes to read badly.
var english = i18n.EnglishCatalog()

// named is floe's name before each mistake the command line tells.
const named = "floe: "

// newRoot returns the command tree, writing to out, and the app its commands run in, which holds their warnings.
func newRoot(env Env, out io.Writer) (*cobra.Command, *app) {
	root := &cobra.Command{
		Use:   "floe",
		Short: "Serve agent-written HTML pages on a local server",
		Long: `Serve agent-written HTML pages on a local server.

Agents: run floe guide first: how to write, check and publish a page. floe skill install <agent> makes a skill
that points your agent to it (floe skill install --help lists the agents).`,
		Version:       version.String(),
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("floe {{.Version}}\n")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageOf(err)
	})
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the floe version",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "floe %s\n", version.String())
			return err //nolint:wrapcheck // a stdout write error needs no extra context
		},
	}, &cobra.Command{
		Use:   "licenses",
		Short: "Print the license notices of floe and of the code built into it",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := cmd.OutOrStdout().Write(licenses.Notices)
			return err //nolint:wrapcheck // a stdout write error needs no extra context
		},
	})
	a := &app{
		env: env, out: out, warnings: nil, told: nil, guard: nil, stopCode: 0, untimed: false, drawer: nil, repo: nil,
	}
	root.AddCommand(
		a.answersCmd(), a.archiveCmd(), a.checkCmd(), a.diagramCmd(), a.drawChildCmd(),
		a.guideCmd(),
		a.iconsCmd(), a.infoCmd(), a.listCmd(), a.partCmd(ownHelp{repository: false}), a.publishCmd(),
		a.rebuildCmd(), a.renderCmd(), a.repositoryCmd(), a.rmCmd(), a.serveCmd(), a.skillCmd(), a.stopCmd(),
		a.tagCmd(), a.taskCmd(), a.templateCmd(ownHelp{repository: false}), a.themeCmd(ownHelp{repository: false}),
	)
	// cobra adds these as it runs: here, so that readable finds them, and their arguments are wrapped below.
	root.InitDefaultHelpCmd()
	// cobra's help takes any words, and answers one that names no command with root's help: its words are a
	// command of root.
	for _, c := range root.Commands() {
		if c.Name() == "help" {
			c.Args = func(_ *cobra.Command, args []string) error { return topic(root, args) }
		}
	}
	root.InitDefaultCompletionCmd()
	// cobra's shell commands take no arguments: wrap words that as floe's own.
	for _, c := range root.Commands() {
		if c.Name() == "completion" {
			for _, shell := range c.Commands() {
				shell.Args = nil
			}
		}
	}
	// Every command's arguments are the user's to fix: cobra's completion command's too. Its --help (and root's
	// --version) are there before readable finds a command: cobra adds them as it runs the one it found, and
	// finds the command past a flag it has not, as one taking the next word (floe --help render).
	var wrap func(c *cobra.Command)
	wrap = func(c *cobra.Command) {
		// A command that takes no arguments leaves Args unset: one with commands below it refuses a word as a
		// command it does not have, and one without says it takes none, as cobra's unknown command reads as a
		// misspelt one.
		if c.Args == nil {
			c.Args = noArgs
			if c.HasSubCommands() {
				c.Args = cobra.NoArgs
			}
		}
		c.Args = usage(c.Args)
		// LIMIT: a command's own PreRunE and PreRun are replaced (cobra runs PreRun only without a PreRunE); chain
		// them after flagGroups when one needs them.
		c.PreRunE = flagGroups
		c.InitDefaultHelpFlag()
		c.InitDefaultVersionFlag()
		for _, sub := range c.Commands() {
			wrap(sub)
		}
	}
	wrap(root)
	return root, a
}

// readable refuses args, a command line, that floe cannot read, before cobra runs it: cobra answers --help
// and --version, and a command that runs nothing with its help, before it checks the arguments and with no
// error, so that a misspelt command would end well. Its flags are read, and such a command is refused the
// arguments it does not take (help takes the topics it has). One that runs is checked by cobra as it runs
// it. cobra's own request for completions, which it adds as it runs, is its own command line, not one to
// refuse. It reads them with floe's commands of its own, so that those that run read their flags once: a flag that
// gathers (a slice) or counts would else hold what it was given twice.
func readable(env Env, args []string) error {
	if len(args) > 0 && slices.Contains([]string{cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd}, args[0]) {
		return nil
	}
	root, _ := newRoot(env, io.Discard)
	cmd, rest, err := root.Find(args)
	if err != nil {
		return usageOf(err)
	}
	if err := cmd.ParseFlags(rest); err != nil {
		return usageOf(err)
	}
	// A command that runs nothing is answered with its help too.
	asked := !cmd.Runnable()
	for _, flag := range []string{"help", "version"} {
		if f := cmd.Flags().Lookup(flag); f != nil && f.Changed {
			asked = true
		}
	}
	if !asked {
		return nil
	}
	return given(cmd, cmd.Flags().Args())
}

// noArgs refuses args given to cmd, a command that takes none and has no commands below it.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = strconv.Quote(arg)
	}
	return usererr.New("cli_no_args", cmd.CommandPath(), strings.Join(quoted, " "))
}

// topic refuses args, the words the help command was given, that name no command of root.
func topic(root *cobra.Command, args []string) error {
	cmd, rest, err := root.Find(args)
	if err != nil {
		return usageOf(err)
	}
	return given(cmd, rest)
}

// given refuses args, written after cmd asked for its help, that cmd does not take: a misspelt command. Help
// is asked of a command without the arguments it needs.
func given(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return cmd.ValidateArgs(args) //nolint:wrapcheck // a usage error already
}
