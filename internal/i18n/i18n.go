// Package i18n renders the messages floe shows to people in their language. Catalogs are Go maps,
// one file per language (messages_<lang>.go), registered at init; a language is added by adding a file.
// Errors carry a key and arguments and are rendered at the boundary: the CLI's exit, in English.
//
// A key missing from a language falls back to the language without its last subtag, one at a time
// (zh-hant-tw to zh-hant to zh, pt-br to pt), then to English, then to the key itself. A tag is read with Tag
// where it comes in (the data's lang, a flag, the languages of words.yaml), so that JA and ja_JP are ja's.
package i18n

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/text/language"
)

// Lang is a language tag in lower case (en, ja, pt-br).
type Lang string

// English is the default and the fallback of every catalog.
const English Lang = "en"

// catalogs maps a language to its messages. It is written only by register, at init.
var catalogs = map[Lang]map[string]string{}

func register(lang Lang, messages map[string]string) {
	table := catalogs[lang]
	if table == nil {
		table = map[string]string{}
		catalogs[lang] = table
	}
	maps.Copy(table, messages)
}

// parent is tag without its last subtag, "" for one of none: zh-hant for zh-hant-tw.
func parent(tag string) string {
	i := strings.LastIndex(tag, "-")
	if i < 0 {
		return ""
	}
	return tag[:i]
}

// Catalog renders messages in one language.
type Catalog struct {
	chain []Lang
}

// New returns the catalog of lang, a tag as Tag reads it. A language without a catalog renders in English.
func New(lang Lang) *Catalog {
	return &Catalog{chain: Fallbacks(lang)}
}

// Tag is the language tag written as tag, as it is matched and written into a page: trimmed of spaces, in lower
// case, with _ read as -, as BCP 47 reads it.
func Tag(tag string) Lang {
	return Lang(strings.ReplaceAll(strings.ToLower(strings.TrimSpace(tag)), "_", "-"))
}

// Again returns the first of tags before tags[i] that is the language tags[i] is, as Tag reads them; "" for
// none. Two tags of one language are a mistake wherever languages are written by tag (lang_twice, the two in the
// order of their names).
func Again(tags []string, i int) string {
	for _, t := range tags[:i] {
		if Tag(t) == Tag(tags[i]) {
			return t
		}
	}
	return ""
}

// Fallbacks lists where to look for a text in lang, in order: lang, lang without its last subtag, one at a
// time, then English: lang is a tag as Tag reads it.
func Fallbacks(lang Lang) []Lang {
	var chain []Lang
	for tag := string(lang); tag != ""; tag = parent(tag) {
		chain = append(chain, Lang(tag))
	}
	if !slices.Contains(chain, English) {
		chain = append(chain, English)
	}
	return chain
}

var english = New(English)

// EnglishCatalog returns the English catalog, which Error() methods render with.
func EnglishCatalog() *Catalog {
	return english
}

// Phrase is an argument of a message worded in the catalog it is rendered with, such as a project or none.
type Phrase interface {
	Phrase(c *Catalog) string
}

// Msg renders the message key with args (fmt verbs; %[n]s when a language reorders them), each Phrase among them
// worded in c. Every message goes through fmt, with or without args, so a literal % is %% in every message.
func (c *Catalog) Msg(key string, args ...any) string {
	// A copy: a mistake's own args are rendered again in another language.
	worded := slices.Clone(args)
	for i, a := range worded {
		if p, ok := a.(Phrase); ok {
			worded[i] = p.Phrase(c)
		}
	}
	return fmt.Sprintf(c.lookup(key), worded...)
}

// Formats returns the unrendered messages whose keys start with prefix, with the same fallback as
// Msg, for a page that renders them itself.
func (c *Catalog) Formats(prefix string) map[string]string {
	formats := map[string]string{}
	for key := range catalogs[English] {
		if strings.HasPrefix(key, prefix) {
			formats[key] = c.lookup(key)
		}
	}
	return formats
}

func (c *Catalog) lookup(key string) string {
	for _, lang := range c.chain {
		if v, ok := catalogs[lang][key]; ok {
			return v
		}
	}
	return key
}

// Langs are the languages with a catalog, by tag.
func Langs() []Lang {
	return slices.Sorted(maps.Keys(catalogs))
}

// EnglishFirst returns the languages floe has words in, English first and the others after it, sorted.
func EnglishFirst() []Lang {
	return append([]Lang{English}, slices.DeleteFunc(Langs(), func(l Lang) bool { return l == English })...)
}

// Lang is the language c renders in, as a page's lang names it.
func (c *Catalog) Lang() Lang {
	return c.chain[0]
}

// FromAcceptLanguage is the language of a catalog that best meets the Accept-Language header, as golang.org/x/text
// reads and matches it; English when none does, or the header cannot be read.
func FromAcceptLanguage(header string) Lang {
	wanted, _, err := language.ParseAcceptLanguage(header)
	if err != nil || len(wanted) == 0 {
		return English
	}
	// English first: what the matcher falls back to.
	langs := EnglishFirst()
	have := make([]language.Tag, len(langs))
	for i, l := range langs {
		have[i] = language.Make(string(l))
	}
	_, i, confidence := language.NewMatcher(have).Match(wanted...)
	if confidence == language.No {
		return English
	}
	return langs[i]
}
