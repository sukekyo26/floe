package tmpl_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"floe/internal/i18n"
	"floe/internal/tmpl"
	"floe/internal/usererr"
)

// A fence in a text part is warned of at the value, in a section, in the stack of details and tabs, and in an item of
// entries, its text and its parts; code in a
// line and an indented block are not. The page is drawn.
func TestWarnFence(t *testing.T) {
	t.Parallel()

	data := "lang: en\ntemplate: report\nsections:\n  - parts:\n" +
		"      - text: \"```sh\\nls\\n```\"\n" +
		"      - text: \"```x``` in a line\"\n" +
		"      - text: \"Para.\\n\\n    indented\"\n" +
		"      - details: {title: d, parts: [{text: \"~~~\\nin details\\n~~~\"}]}\n" +
		"      - tabs: [{title: a, parts: [{text: \"```\\nin tabs\\n```\"}]}, {title: b, parts: [{text: plain}]}]\n" +
		"      - entries: [{title: e, text: \"```\\nin an item\\n```\"}]\n" +
		"      - entries: [{title: e, parts: [{text: \"```\\nin its parts\\n```\"}]}]\n"
	page, warnings, err := tmpl.Draw(floeKit(t), "d.yaml", []byte(data), none)
	if err != nil || page == nil {
		t.Fatalf("Draw = %d bytes, %s", len(page), told(err))
	}
	want := "d.yaml:5:15: warning: " + fence + "\nd.yaml:8:44: warning: " + fence + "\nd.yaml:9:42: warning: " + fence +
		"\nd.yaml:10:36: warning: " + fence + "\nd.yaml:11:45: warning: " + fence
	if got := laid(warnings); got != want {
		t.Errorf("warnings\n%s\nwant\n%s", got, want)
	}
}

// A fence in Markdown of a template's own, where no code part stands, is not warned of; a page with a mistake
// gives no warning.
func TestWarnNotHere(t *testing.T) {
	t.Parallel()

	schema := `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
"properties": {"m": {"type": "string", "format": "markdown"}}}`
	k := ownKit(t, nil, mine(strings.Replace(minePage, "{{with .Data.note}}", "{{with .Data.m}}", 1), schema, nil))
	if _, warnings, err := tmpl.Draw(k, "d.yaml", []byte("lang: en\ntemplate: mine\nm: \"```\\ncode\\n```\"\n"), none); err != nil || warnings != nil {
		t.Errorf("own Markdown: %v, %s", warnings, told(err))
	}
	data := "lang: en\ntemplate: report\nsections:\n  - parts:\n" +
		"      - text: \"```\\ncode\\n```\"\n" +
		"      - table: {columns: [{title: x}], rows: [[a, b]]}\n"
	if _, warnings, err := tmpl.Draw(floeKit(t), "d.yaml", []byte(data), none); err == nil || warnings != nil {
		t.Errorf("with a mistake: %v, %v", warnings, err)
	}
}

// floe's templates draw their examples without a warning.
func TestFloeExamplesWarnNot(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	_, _, _, templates := k.Names()
	for _, name := range templates {
		tp, _, err := k.Template(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, warnings, err := tmpl.Draw(k, name+"/example.yaml", englishExample(tp), tmpl.Options{Theme: "", Untitled: "", Images: exampleImages(t, name), ImagesDir: ""}); err != nil || warnings != nil {
			t.Errorf("%s: %s\n%s", name, laid(warnings), told(err))
		}
	}
}

// A fence in a text part of more, in floe's templates whose example has it, is warned of at the value.
func TestWarnFenceInMore(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	_, _, _, templates := k.Names()
	checked := 0
	for _, name := range templates {
		tp, _, err := k.Template(name)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(englishExample(tp)), "\n")
		at := slices.Index(lines, "more:")
		if at < 0 {
			continue
		}
		checked++
		lines = slices.Insert(lines, at+1, "  - heading: h", "    parts:", "      - text: \"```\\nls\\n```\"")
		_, warnings, err := tmpl.Draw(k, "d.yaml", []byte(strings.Join(lines, "\n")), none)
		if want := fmt.Sprintf("d.yaml:%d:15: warning: %s", at+4, fence); err != nil || laid(warnings) != want {
			t.Errorf("%s: %s\nwant\n%s\n%s", name, laid(warnings), want, told(err))
		}
	}
	if checked == 0 {
		t.Error("no example of floe's templates has more")
	}
}

// A fence in the text of a step of runbook, in its steps and in its rollback, is warned of at the value.
func TestWarnFenceInSteps(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	tp, _, err := k.Template("runbook")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(englishExample(tp)), "\n")
	step := "  - { title: t, text: \"```\\nls\\n```\" }"
	steps, back := slices.Index(lines, "steps:"), slices.Index(lines, "rollback:")
	if steps < 0 || back < steps {
		t.Fatal("runbook's example has no steps, or no rollback after them")
	}
	// The rollback's goes in first, so that steps' leaves the line of rollback: one further down.
	lines = slices.Insert(lines, back+1, step)
	lines = slices.Insert(lines, steps+1, step)
	_, warnings, err := tmpl.Draw(k, "d.yaml", []byte(strings.Join(lines, "\n")), none)
	want := fmt.Sprintf("d.yaml:%d:23: warning: %s\nd.yaml:%d:23: warning: %s", steps+2, fence, back+3, fence)
	if err != nil || laid(warnings) != want {
		t.Errorf("%s\nwant\n%s\n%s", laid(warnings), want, told(err))
	}
}

// A fence in a text part of a slide is warned of at the value.
func TestWarnFenceInSlides(t *testing.T) {
	t.Parallel()

	k := floeKit(t)
	tp, ok, err := k.Template("slides")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("floe has no template slides")
	}
	lines := strings.Split(string(englishExample(tp)), "\n")
	at := slices.Index(lines, "    parts:")
	if at < 0 {
		t.Fatal("slides' example has no slide of parts")
	}
	lines = slices.Insert(lines, at+1, "      - text: \"```\\nls\\n```\"")
	_, warnings, err := tmpl.Draw(k, "d.yaml", []byte(strings.Join(lines, "\n")), none)
	if want := fmt.Sprintf("d.yaml:%d:15: warning: %s", at+2, fence); err != nil || laid(warnings) != want {
		t.Errorf("%s\nwant\n%s\n%s", laid(warnings), want, told(err))
	}
}

const fence = "this text holds a fenced block of code on its line 1, drawn as plain code: write code in a code part and commands in a terminal part, which show them under their file or prompt with a copy button"

// laid lays warnings out as the command line does.
func laid(warnings []*usererr.Error) string {
	return usererr.Report{Mistakes: nil, Failure: "", Warnings: usererr.Warn(i18n.EnglishCatalog(), warnings)}.Render("floe: ")
}
