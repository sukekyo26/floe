package kit

import (
	"bytes"
	"slices"

	"floe/internal/i18n"
)

// Example is an example data file of a template or part in one language: the file its mistakes name, and its text.
type Example struct {
	Lang   i18n.Lang
	File   string
	Source []byte
}

// exampleFile is the name of the example of a template or part in lang: example.yaml in English, example.<lang>.yaml
// in another language of the management page's.
func exampleFile(lang i18n.Lang) string {
	if lang == i18n.English {
		return "example.yaml"
	}
	return "example." + string(lang) + ".yaml"
}

// exampleFiles are the names of the examples in every language, English first, as the lists of files hold them.
func exampleFiles() []string {
	langs := i18n.EnglishFirst()
	out := make([]string, len(langs))
	for i, l := range langs {
		out[i] = exampleFile(l)
	}
	return out
}

// ShowsFile reports whether floe template show and floe part show print the file name of a template or part: not
// an example in a language but English, which floe reads only to draw the help's sample in that language. Agents are
// shown the English example alone, as an example in another language would be a second one to read and follow.
func ShowsFile(name string) bool {
	return name == exampleFile(i18n.English) || !slices.Contains(exampleFiles(), name)
}

// examples are the examples of a template or part read, English first, those there are alone.
type examples []Example

// readExamples reads the examples of the directory name of d, in every language, file naming each as shown.
func readExamples(d Dir, name string, file func(string) string) (examples, error) {
	var out examples
	for _, l := range i18n.EnglishFirst() {
		src, ok, err := readFile(d, name, exampleFile(l))
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, Example{Lang: l, File: file(exampleFile(l)), Source: src})
		}
	}
	return out, nil
}

// has reports whether e has an example in lang.
func (e examples) has(lang i18n.Lang) bool {
	return slices.ContainsFunc(e, func(x Example) bool { return x.Lang == lang })
}

// all returns a copy of e.
func (e examples) all() []Example {
	out := make([]Example, len(e))
	for i, x := range e {
		out[i] = Example{Lang: x.Lang, File: x.File, Source: bytes.Clone(x.Source)}
	}
	return out
}

// in returns a copy of the example of e in lang, else of the English one; false for neither.
func (e examples) in(lang i18n.Lang) (Example, bool) {
	all := e.all()
	for _, want := range []i18n.Lang{lang, i18n.English} {
		if i := slices.IndexFunc(all, func(x Example) bool { return x.Lang == want }); i >= 0 {
			return all[i], true
		}
	}
	return Example{Lang: "", File: "", Source: nil}, false
}
