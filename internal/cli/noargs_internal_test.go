package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"floe/internal/usererr"
)

// A command that takes no arguments and has no commands below it says it takes none, in floe's words: cobra's
// unknown command reads as a misspelt command. One with commands below it refuses a word as a command it does not
// have, in cobra's words, but one that takes an argument of its own too (floe answers <slug>), which reads it. Every
// command of the tree is asked, cobra's too, so a new one that writes cobra.NoArgs without commands below it fails
// here.
func TestNoArgsWords(t *testing.T) {
	t.Parallel()

	root, _ := newRoot(Env{Stdout: io.Discard, Stderr: io.Discard, Dir: "", Getenv: nil, Stdin: nil, Exit: nil}, io.Discard)
	x := []string{"x"}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			walk(sub)
		}
		if c.Name() == "help" {
			return // its words are a command of root
		}
		err := c.ValidateArgs(x)
		if c.HasSubCommands() && strings.Contains(c.Use, "<") {
			if err != nil {
				t.Errorf("%s x = %v: it takes an argument of its own beside its commands", c.CommandPath(), err)
			}
			return
		}
		if err != nil && !errors.As(err, new(usageError)) {
			t.Errorf("%s x = %v, not a usage error", c.CommandPath(), err)
		}
		said := ""
		if err != nil {
			said = usererr.Tell(english, err).Render("")
		}
		unknown := cobra.NoArgs(c, x).Error()
		if c.HasSubCommands() != strings.Contains(said, unknown) {
			t.Errorf("%s x said %q; with commands below it %v, want cobra's %q only then",
				c.CommandPath(), said, c.HasSubCommands(), unknown)
		}
	}
	walk(root)

	// Every argument given is said, on each way to the arguments: running, --help, and the help command.
	for _, c := range []struct {
		args       []string
		path, gave string
	}{
		{[]string{"template", "check", "memo", "extra"}, "floe template check", `"memo" "extra"`},
		{[]string{"part", "check", "quote", "--help"}, "floe part check", `"quote"`},
		{[]string{"help", "version", "x"}, "floe version", `"x"`},
		{[]string{"completion", "bash", "x"}, "floe completion bash", `"x"`},
		{[]string{"licenses", `a"b`}, "floe licenses", `"a\"b"`},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(c.args, Env{Stdout: &stdout, Stderr: &stderr, Dir: "", Getenv: nil, Stdin: nil, Exit: nil})
		want := english.Msg("cli_usage", english.Msg("cli_no_args", c.path, c.gave))
		if code != exitUsage || stdout.Len() != 0 || !strings.Contains(stderr.String(), want) {
			t.Errorf("floe %q = %d, stdout %q, stderr %q; want %d and %q", c.args, code, stdout.String(), stderr.String(),
				exitUsage, want)
		}
	}
}
