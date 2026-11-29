package kit

import (
	"maps"
	"slices"
	"strings"

	"floe/internal/css"
	"floe/internal/cycle"
	"floe/internal/doc"
	"floe/internal/i18n"
	"floe/internal/rules"
	"floe/internal/schema"
	"floe/internal/usererr"
	"floe/internal/yamlpos"
)

// check checks what k read itself, not its base: the rules over the values read made. A part holds
// schema.json, part.html and part.css, and a look part.css alone; their CSS and a theme's are what floe can
// put in a layer (css); a part's schema is what a part may hold, and a shared schema is checked from its root
// (schema.CheckPart); page.html and part.html escape (escapeMistake); the looks they take are parts or looks,
// and none takes its own; a template holds page.html and schema.json. Every mistake is told together, Sorted.
func check(k *Kit) error {
	var found usererr.List
	add := func(err error) error { return found.Add(err) }
	for _, name := range slices.Sorted(maps.Keys(k.parts)) {
		if err := add(checkPart(k.parts[name])); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(k.shared)) {
		if err := add(k.shared[name].schema.CheckPart()); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(k.looks)) {
		l := k.looks[name]
		if !l.hasCSS {
			found = append(found, usererr.NewAt(l.dir, 0, 0, "kit_part_files"))
		}
		found = append(found, unread(l.dir, l.unread, "kit_look_unread")...)
		if err := add(css.Check(under(l.dir, "part.css"), l.css)); err != nil {
			return err
		}
	}
	found = append(found, k.checkLooks()...)
	for _, name := range slices.Sorted(maps.Keys(k.themes)) {
		if err := add(checkTheme(k.themes[name])); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(k.templates)) {
		if err := add(checkTemplate(k.templates[name])); err != nil {
			return err
		}
	}
	if err := add(checkFloeCSS(k)); err != nil {
		return err
	}
	found = append(found, ownCSS(k)...)
	return found.Sorted().Err()
}

// ownCSS refuses, in the CSS of the themes, parts, looks and templates k read itself over floe's, a --radius-small or
// --radius-pill whose value is not one item: floe's parts read them as one corner, a bar's rx and a pill's min(), which
// two lengths or a / void without a word. It reads the values alone, no selector nor place (css.RadiusLength). It runs
// over floe's alone, not over a Kit read over none (Load(nil, …) checks no corner): floe's own CSS is checked by the
// tests, and the examples of internal/css/lint read over none hold corners of two lengths.
// LIMIT: a part of one's own that reads its --radius-pill as it is (border-radius: var(--radius-pill)) would draw two
// lengths, and is refused too: whether a pill or a bar of floe's is in it is the data's, which the CSS does not tell.
func ownCSS(k *Kit) usererr.List {
	if k.base == nil {
		return nil
	}
	var found usererr.List
	refuse := func(file string, src []byte) {
		for _, c := range css.RadiusLength(src) {
			found = append(found, usererr.NewAt(file, c.Line, c.Column, "kit_css_radius_length", c.Name, c.Value))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(k.themes)) {
		t := k.themes[name]
		refuse(under(t.dir, "palette.css"), t.palette)
		refuse(under(t.dir, "base.css"), t.base)
		refuse(under(t.dir, "markdown.css"), t.markdown)
		for _, of := range slices.Sorted(maps.Keys(t.partsCSS)) {
			refuse(under(t.dir, of+".css"), t.partsCSS[of])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(k.parts)) {
		refuse(under(k.parts[name].dir, "part.css"), k.parts[name].css)
	}
	for _, name := range slices.Sorted(maps.Keys(k.looks)) {
		refuse(under(k.looks[name].dir, "part.css"), k.looks[name].css)
	}
	for _, name := range slices.Sorted(maps.Keys(k.templates)) {
		refuse(under(k.templates[name].dir, "page.css"), k.templates[name].css)
	}
	return found
}

// checkPart checks the files, the CSS, the schema, the checks' for and the escaping of p, and that its part.html
// gives the functions bound to the part no argument (boundArgs).
func checkPart(p *Part) error {
	var found usererr.List
	if p.pages == nil || !p.hasCSS {
		found = append(found, usererr.NewAt(p.dir, 0, 0, "kit_part_files"))
	}
	found = append(found, unread(p.dir, p.unread, "kit_part_unread")...)
	found = append(found, forMistakes(p.checks, p.schema)...)
	errs := []error{css.Check(under(p.dir, "part.css"), p.css), p.schema.CheckPart()}
	if p.pages != nil {
		errs = append(errs, escapeMistake(p.pages[""], p.pageSrc, under(p.dir, "part.html")))
		found = append(found, boundArgs(p.pages[""], p.pageSrc, p.dir)...)
	}
	for _, err := range errs {
		if failed := found.Add(err); failed != nil {
			return failed
		}
	}
	return found.Err()
}

// checkLooks refuses a look that k's own parts and looks take that is no part or look of k or its base, and,
// when they name none such, each cycle of looks taken that one of them is in: the CSS of a look goes before
// that of those that take it, an order a cycle has none of; and, when there is none, marks: written twice
// (checkMarks).
func (k *Kit) checkLooks() usererr.List {
	own := map[string][]taken{}
	for name, p := range k.parts {
		own[name] = p.looks
	}
	for name, l := range k.looks {
		own[name] = l.looks
	}
	var found usererr.List
	for _, name := range slices.Sorted(maps.Keys(own)) {
		for _, t := range own[name] {
			if !k.isPartOrLook(t.name) {
				found = append(found, yamlpos.New(t.file, t.at, "kit_look_unknown", t.name))
			}
		}
	}
	if found != nil {
		return found
	}
	if found = k.lookCycles(own); found != nil {
		return found
	}
	return k.checkMarks(own)
}

// lookCycles refuses each cycle of the looks the parts and looks of k and its base take that one of own is
// in, at the first of own in it, at the look it takes next in it.
func (k *Kit) lookCycles(own map[string][]taken) usererr.List {
	parts, looks, _, _ := k.Names()
	all := slices.Sorted(slices.Values(slices.Concat(parts, looks)))
	takes := map[string][]taken{}
	uses := map[string][]string{}
	for _, name := range all {
		if p, ok := k.Part(name); ok {
			takes[name] = p.looks
		} else if l, ok := k.Look(name); ok {
			takes[name] = l.looks
		}
		uses[name] = names(takes[name])
	}
	var found usererr.List
	for _, c := range cycle.Of(all, uses) {
		i := slices.IndexFunc(c[:len(c)-1], func(name string) bool { _, mine := own[name]; return mine })
		if i < 0 {
			continue
		}
		at := slices.IndexFunc(takes[c[i]], func(t taken) bool { return t.name == c[i+1] })
		t := takes[c[i]][at]
		// The path from the name told, round to it.
		path := slices.Concat(c[i:len(c)-1], c[:i+1])
		key := "kit_look_cycle_part"
		if _, ok := k.Look(c[i]); ok {
			key = "kit_look_cycle_look"
		}
		found = append(found, yamlpos.New(t.file, t.at, key, c[i], strings.Join(path, " → ")))
	}
	return found
}

// checkMarks refuses each part or look of k's own (own, by the looks each takes) that, with the looks it takes,
// writes marks: more than once: an element they all reach would be rows of two kinds. A look it takes that holds two
// itself is the one told. It is told at its own marks:, else at the name in its looks: that brings the second.
func (k *Kit) checkMarks(own map[string][]taken) usererr.List {
	var found usererr.List
	for _, name := range slices.Sorted(maps.Keys(own)) {
		all := k.marking(name)
		if len(all) < 2 || slices.ContainsFunc(own[name], func(t taken) bool { return len(k.marking(t.name)) >= 2 }) {
			continue
		}
		at := k.marksOf(name)
		if at.name == "" {
			at = k.second(own[name])
		}
		found = append(found, yamlpos.New(at.file, at.at, "kit_marks_twice", name, all[0], all[1]))
	}
	return found
}

// marking returns, of the part or look name and the looks it takes, those that write marks:, in that order.
func (k *Kit) marking(name string) []string {
	var found []string
	for _, n := range append([]string{name}, k.Taken(name)...) {
		if k.Marks(n) != "" && !slices.Contains(found, n) {
			found = append(found, n)
		}
	}
	return found
}

// second returns the first of looks whose looks bring a second that writes marks:.
func (k *Kit) second(looks []taken) taken {
	var seen []string
	for _, t := range looks {
		for _, n := range k.marking(t.name) {
			if !slices.Contains(seen, n) {
				seen = append(seen, n)
			}
		}
		if len(seen) >= 2 {
			return t
		}
	}
	var none taken
	return none
}

// unread refuses each file of the directory dir that it holds and floe does not read, with key.
func unread(dir string, files []string, key string) usererr.List {
	found := make(usererr.List, 0, len(files))
	for _, f := range files {
		found = append(found, usererr.NewAt(under(dir, f), 0, 0, key))
	}
	return found
}

// checkFloeCSS checks floe's base.css and defaults.css, of floe's Kit alone: a Kit read over it holds neither.
func checkFloeCSS(k *Kit) error {
	var errs []error
	if k.baseCSS != nil {
		errs = append(errs, css.Check("base.css", k.baseCSS))
	}
	if k.defaultsCSS != nil {
		errs = append(errs, css.Check("defaults.css", k.defaultsCSS))
	}
	return usererr.Collect(errs...)
}

// checkTheme checks the CSS of t, palette.css as the others; and refuses a file it does not read, of no part or
// look.
func checkTheme(t *Theme) error {
	errs := []error{unread(t.dir, t.unread, "kit_theme_unread").Err()}
	if t.palette != nil {
		errs = append(errs, css.Check(under(t.dir, "palette.css"), t.palette))
	}
	if t.base != nil {
		errs = append(errs, css.Check(under(t.dir, "base.css"), t.base))
	}
	if t.markdown != nil {
		errs = append(errs, css.Check(under(t.dir, "markdown.css"), t.markdown))
	}
	for _, name := range slices.Sorted(maps.Keys(t.partsCSS)) {
		errs = append(errs, css.Check(under(t.dir, name+".css"), t.partsCSS[name]))
	}
	return usererr.Collect(errs...)
}

// checkTemplate checks that t holds page.html, schema.json and example.yaml, whose template: names t, and no
// file it does not read, its page.css, and its page's escaping.
func checkTemplate(t *Template) error {
	var found usererr.List
	files := map[string]bool{
		"page.html": t.pages != nil, "schema.json": t.hasSchema, "example.yaml": t.examples.has(i18n.English),
	}
	for file, has := range files {
		if !has {
			found = append(found, usererr.NewAt(t.dir, 0, 0, "kit_template_file", file))
		}
	}
	errs := []error{
		found.Err(), exampleNames(t), forMistakes(t.checks, t.schema).Err(), css.Check(under(t.dir, "page.css"), t.css),
	}
	if t.pages != nil {
		errs = append(errs, escapeMistake(t.pages[""], t.pageSrc, under(t.dir, "page.html")))
	}
	errs = append(errs, unread(t.dir, t.unread, "kit_template_unread").Err())
	return usererr.Collect(errs...)
}

// exampleNames refuses each example of t, in any language, whose template: names another: floe template check would
// check that one, and the help would show it as t's. An example that cannot be read is told when it is drawn.
func exampleNames(t *Template) error {
	var found usererr.List
	for _, e := range t.examples {
		d, _ := doc.Read(e.File, e.Source, "") //nolint:errcheck // told when it is drawn
		if d == nil || d.Template == "" || d.Template == t.name {
			continue
		}
		found = append(found, yamlpos.New(d.File, d.Where["template"], "kit_example_name", exampleFile(e.Lang), d.Template,
			t.name))
	}
	return found.Err()
}

// forMistakes refuses each for of checks, of the schema c, through a key no value the schema allows there may hold
// (S10, schema.Forbidding): such a check finds no item whatever the data, and passes unseen or refuses the data.
func forMistakes(checks *rules.Checks, c *schema.Compiled) usererr.List {
	if checks == nil || c == nil {
		return nil
	}
	var found usererr.List
	for _, f := range checks.Fors() {
		if key, ok := c.Forbidding(strings.Split(f.Path, ".")); ok {
			found = append(found, yamlpos.New(checks.File(), f.At, "kit_for_undeclared", f.Path, key))
		}
	}
	return found
}
