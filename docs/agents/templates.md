# Templates

A template is the page a data file is drawn into: a directory that says what the data file may hold, how the page is laid out and what goes with it. A data file names its template with `template:` (`floe guide` tells how to write a data file). `floe template list` lists the templates, floe's and yours. For a part of your own, see `floe part guide`; for a theme, `floe theme guide`.

In a repository with `.floe/repository.yaml`, put `floe repository` before every command of this doc and set no `FLOE_*_DIR`: its templates are in `.floe/templates`, and without it floe reads and writes your own.

## What to read

Read the sections of your task:

| To | Read |
|---|---|
| Make a template | *Where templates are*, *Make one in another directory* and *Files*, then the section of each file you write |
| Add, rename or remove a key of the data | *schema.json*, *example.yaml* (and `example.ja.yaml` when there is one) and *page.html*; *words.yaml* when the page draws a word for the key; *checks.yaml* and *computed.yaml* when an expression names it |
| Draw an item of the data as a part | *Parts in a template* |
| Show a status or a caution the template words itself | *Statuses and cautions* and *words.yaml* |
| Lay out or colour the page | *page.css*, *Looks to borrow* and *The palette* |
| Refuse data that a schema cannot | *checks.yaml* |
| Show a value computed from the data | *computed.yaml* |
| Show an image | *Images* |
| Mend what `floe template check` tells | *What `floe template check` refuses* |

## Where templates are

- A template is a directory in your templates' directory, named after the template: `FLOE_TEMPLATES_DIR` (default `$XDG_CONFIG_HOME/floe/templates`, else `~/.config/floe/templates`), or `.floe/templates` under `floe repository`.
- `~` is your home (`%USERPROFILE%` on Windows), and floe does not expand it: set the variable to a whole path.
- `floe template new memo` makes the smallest one, `memo`: a `page.html`, a `schema.json` and an `example.yaml` to fill in.
- A file directly in your templates' directory is ignored without a message: put a template's files in its directory.
- The name MUST be lower case letters, digits, `-` and `_`, starting with a letter or a digit.
- Do not give a template the name of one of floe's, unless it is to replace it (a template of yours hides floe's of that name for every page that names it, and nothing says so).
- A directory in your templates' directory, and anything in a template's directory, MUST NOT be a link to a directory. A link to a file is not refused: floe reads the file it leads to.
- Every file there MUST be a regular file: floe refuses a FIFO or a device without reading it.
- Your templates' directory MUST NOT be the directory of your parts or of your themes, a directory above either, or a directory under either: floe would read the files of one as those of the other.
- A mistake floe finds as it reads your templates, parts, looks, shared schemas and themes (a file it cannot read, a `page.html` that does not parse) stops every page, whether or not the page uses it (a page of `report` too), until it is fixed: `floe check`, `floe render`, and the server's publishes and linked pages alike. One found as a page is drawn, as a word `words.yaml` lacks, stops only that page (*words.yaml*).
- `floe template check` and `floe part check` (`floe theme check` the same) list the mistakes found as they read, all of them.
- A published page is drawn with the server's templates. After you change one, `floe rebuild` draws the stored pages again with it.

### Make one in another directory

`floe repository` uses no server: in a repository, make the template in place with `floe repository template new` and check it with `floe repository template check`.

The server reads your templates again as soon as you save one, so a template half written stops the server's pages for everyone who uses it. Write a new template in another directory, and move it in once it is checked:

1. Make your templates' directory if it is not there, and a directory for new templates on the same file system (so that moving the template in is done at once), and set `FLOE_TEMPLATES_DIR` to its whole path for each command below (in a shell that keeps no variable between commands, on each command).
2. `floe template new memo` makes `memo` there.
3. Write its files (*What to read*).
4. Run `floe template check` until it tells no mistake, and check that the line it then prints names the other directory and `memo` (*What `floe template check` refuses*).
5. Write a data file of `template: memo` for each language the template has words of, draw each with `floe render` (`--out-dir` names where the page goes), and open the pages: the check does not look at how the page is laid out, nor at CSS that does nothing (*What `floe template check` refuses*), nor at a word missing in a language no example is in (*words.yaml*).
6. Move the directory `memo` into your templates' directory, and stop setting `FLOE_TEMPLATES_DIR`.

- `floe template check` and `floe render` draw without the server. Do not `floe publish` while `FLOE_TEMPLATES_DIR` is set to the other directory: a server running refuses it (it draws with the directories it was started with), and with none running, the publish starts one on the other directory.
- To change a template you have, copy it to the other directory, change and check it there, then move the old one out of your templates' directory and this one in.
- To keep templates in a repository with the documents drawn of them, see `floe repository guide`.
- Parts and themes are made the same way, with `FLOE_PARTS_DIR`, `floe part new` and `floe part check`, and `FLOE_THEMES_DIR`, `floe theme new` and `floe theme check` (`floe part guide`, `floe theme guide`).

## Files

`floe template show <template>` lists the themes and the files a template reads (floe's too), its schema and example first, and `floe template show <template> page.css` prints one. It leaves `example.ja.yaml` out of both: the list does not name it, and named, it is refused as a file the template has not, though it is there.

| File | In a template | What it holds |
|---|---|---|
| `page.html` | required | The page, a Go html/template (*page.html*) |
| `schema.json` | required | What a data file may write of the template, as JSON Schema (*schema.json*) |
| `example.yaml` | required | A data file to start from, which `floe template check` draws (*example.yaml*) |
| `example.ja.yaml` | optional | `example.yaml` written in Japanese, which the management page's help draws as the template's sample when the help is in Japanese (`example.yaml` without it; *example.yaml*) |
| `page.css` | optional | The page's CSS, around the parts (*page.css*) |
| `checks.yaml` | optional | Relations between items that a schema cannot say (*checks.yaml*) |
| `computed.yaml` | optional | Values computed from the data (*computed.yaml*) |
| `words.yaml` | optional | The template's words, by language (*words.yaml*) |
| `assets/` | optional | Images `page.html` shows with `asset` (*Images*) |

- A file or directory of any other name MUST NOT be in a template: floe refuses it.
- A name that begins with `.` (`.git/`, `.DS_Store`) is skipped, neither read nor refused.
- `example.yaml` MUST name the template of its directory (`template: memo`).

## schema.json

A JSON Schema (2020-12) of the data file's items.

- The root's `description` is the template's description, which `floe template list` and `floe template show <template>` print: say there what the page is for.
- `$schema` MUST be `https://json-schema.org/draft/2020-12/schema` or the 2019-09 one, or be left out.
- The file MUST be one JSON value, not empty, with no key twice in an object.
- `lang`, `template`, `theme` and `title` are read by floe, which leaves them out of what the schema checks: the schema MUST NOT declare them under `properties` or require them.
- A data file without `title:` takes its slug as the page's title (`.Title`, *page.html*). To refuse one, write this check in *checks.yaml*, which refuses `title: ''` and spaces alone too:

  ```yaml
  - field: title
    expr: 'doc.title != nil'
    message: 'give the page a title'
  ```

- *checks.yaml* and *computed.yaml* see `title` as nil when it is left out, empty or spaces alone, and else as written without the spaces at its ends; never as the slug.
- The `additionalProperties` of the root MUST NOT hold a part or an item of a format of floe's (it would draw those keys too): declare the items of the page under `properties`.
- floe reaches a part, or an item of a format of floe's (`markdown`, `html`, `image`), only by walking from the root through `properties`, `additionalProperties` and `items`, and through a `$ref` to `#/$defs/…`. The schema MUST place each one so.
- floe refuses a part or such an item under any other keyword (`if`, `then`, `oneOf`, `allOf` and the rest), and a format of floe's beside a `$ref` to a part (a `description` beside it is fine).
- An item `prefixItems` takes comes to `page.html` as written: a part or a format of floe's in `items` does not draw that item (in draft 2020-12, `items` beside `prefixItems` takes only the items after them).
- Read a key of such an item with `index`, as `{{with index . "more"}}…{{end}}`, not as `.more` (a key it leaves out is not there, not nil, so `.more` stops the drawing where `more` is left out).
- A `$ref` MUST name a part or a schema the parts share, whole (`floe:///parts/table.json`), or a place in the schema's own file (`#/$defs/row`). One out of floe (`file://`, `https://`), into a part (`floe:///parts/table.json#/properties/rows`) or to a part there is none of is refused.
- The root of the schema MUST NOT take an `$id`.
- An entry of `$defs` that no `$ref` reaches is not read: floe neither draws nor checks what it holds.
- A `$ref` MUST NOT lead back to itself through `$ref`s alone (a `$defs` that names itself, two that name each other), under `not`, `anyOf` or `if` too: no value passes it, and floe refuses it where it is written. A schema may name itself across `properties`, `additionalProperties` or `items`, as a tree's does.
- Write `"additionalProperties": false` so that a misspelt key is refused: the `schema.json` that `floe template new memo` makes has none.
- To refuse a key only under a condition, list under `then` the keys the condition takes, with `"additionalProperties": false`: the refusal names the key, where `false` for the key says only `false schema`. The list copies `properties`: add a key to both.
- floe checks every `format` of draft 2020-12 but `idn-email` and `idn-hostname` as the JSON Schema library does, and `period` and `semver` besides (`date` takes `2026-02-28`, `date-time` `2026-02-28T10:00:00Z`). It tells a mistake in the library's words at the value (`'2026-02-30' is not valid date: …`).
- A `format` floe does not check, those two and any other name, a misspelt one too, passes every value. `markdown`, `html` and `image` are floe's own (below).
- A mistake names a `pattern` with each `\` doubled (the pattern `^S\d+$` is told as `'S1a' does not match pattern '^S\\d+$'`).
- Check again after mending a `format` mistake (the value's `pattern`, `minLength` and `maxLength` are told only then).
- `email` takes an address of ASCII alone (`'山田@例.jp' is not valid email: invalid character '山'`). For one that may hold other characters, write `idn-email`, and a `pattern` or a check of *checks.yaml* if it is to be checked.
- Link to an `email` item as `<a href="mailto:{{.Data.email}}">` (it holds no scheme).
- `uri` takes a URL of any scheme (`javascript:alert(1)`, `tel:+1-555-0100`), and refuses one without a scheme (`'example.com' is not valid uri: relative url`; `uri-reference` takes it).
- In a URL attribute (`href`, `src`), html/template writes `#ZgotmplZ` for a scheme other than `http`, `https` and `mailto` (upper or lower case alike), and floe refuses the page at the data file's `template:`, not at the value.
- To refuse such a value at its line, write a `pattern` beside the format: `"link": {"type": "string", "format": "uri", "pattern": "^(https?|mailto):"}` (it is case-sensitive, and refuses `HTTPS://`).
- To link by another scheme, write the scheme in `page.html` and the value after it, as `<a href="tel:{{.Data.phone}}">`: html/template escapes the value there, and floe draws it.

An item of `"format": "markdown"`:

- It is Markdown text: `{{.Data.text}}` draws it as HTML, in the box of a template's own Markdown (`<div data-floe-markdown>`), as `{{markdown}}` does.
- floe's base spaces the box's blocks `--floe-room` apart, and sizes its `h1` 1.05em, its `h2` 1em and its `h3` to `h6` 0.95em, as a part text's.
- In `page.css`, select your own headings by what holds them outside the box (`header h1`, `section > h2`), not by the element alone (`h2 { … }`): `page.css` and the theme's `base.css` reach in this box, unlike a part text's, and would restyle the author's headings too.
- Placed in the box of a part that `page.html` writes (`<div data-floe-part="note">{{.Data.text}}</div>`), it is spaced `--floe-room` apart still, and `page.css` does not reach it, as it stops at the part's box.

An item of `"format": "html"`:

- It goes in as it is, a template's or a part's alike.
- It MUST NOT leave an element open, and MUST NOT close an element that the page around it opened (floe reads the page drawn the way a browser does): write each element whole. A `</div>` where the page has no `<div>` open closes nothing, and is not refused.
- `page.html`, or the `part.html` of a part holding it, puts it where elements go, not in a text or an attribute (`<title>`, `title="…"`), where HTML does not work: floe refuses it at the item.

An item of `"format": "image"` is the path of an image, relative to the data file's directory and under it (*Images*).

## example.yaml

A data file of the template, to start one from: `floe template show <template> example.yaml` prints it, and `floe template check` draws it as `floe check` draws a data file.

- Write every item the template takes, so that the check reaches every part of `page.html`.
- `example.ja.yaml`, if you keep one, is the same data file in Japanese (`lang: ja`): write the same keys and parts as in `example.yaml`. `floe template check` draws it as it draws `example.yaml`, and refuses it the same way when it names another template.

## page.html

`page.html` is a Go html/template, which escapes what it inserts. `floe template new memo` writes this one, the smallest page floe takes:

```html
<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
</head>
<body>
</body>
</html>
```

- Start the page with `<!doctype html>` (floe adds none).
- Write the viewport `<meta>`.
- You need not write a charset: a page opened without floe's server (`floe render`, a download) gets one from floe, first in its head, and the server sends it in its header (floe's own templates write one all the same).
- The page drawn MUST NOT hold a `<style>` (write the CSS in `page.css`), a `<base>`, a `<noscript>`, or a `<meta>` other than its charset and viewport, whoever writes it: `page.html`, a part's `part.html` or an item of the data. floe refuses it at the data file's `template:`, as the page is drawn.
- Inside a `<select>`, the page drawn MUST NOT hold an element whose content HTML reads as text (`<script>`, `<textarea>`, `<title>`, `<iframe>` and the like), nor an `<svg>` or a `<math>`.
- The page drawn MUST NOT hold a `<template>` that HTML reads as a `<template>` element inside an `<svg>` or a `<math>`, as in `<svg><foreignObject><template>x</template></foreignObject></svg>`: HTML's reader leaves out the rest of the page past it, and floe refuses the page (`<svg><template>x</template></svg>` is an svg element, and passes).
- `data-floe-part` MUST name one part that exists (`data-floe-part="note"`): floe refuses the name of a part there is none of, a look's name (take a look with `data-floe-look`), and a value that is not one name as written (empty, or two or more names separated by spaces): `floe template check` where `page.html` writes the value as it is, drawn or not, a page drawn where the template builds it.

`page.html` sees these, besides html/template's own functions (`printf`, `index`, `eq` and the rest):

| Name | What it is |
|---|---|
| `.Title` | The page's title: the data file's `title:`, else the slug |
| `.Lang` | The page's language: the data file's `lang:`, which every data file has |
| `.Data` | The data file's items as written, `lang`, `template`, `theme` and `title` too. One of those four, which the schema cannot declare, is missing when not written, and naming it (`{{.Data.title}}`) stops the drawing: test it with `{{with index .Data "title"}}`. A part comes drawn (*Parts in a template*), as does an item of `"format": "markdown"` (its HTML) or `"format": "image"` (a data URI); an item of `"format": "html"` is the HTML as written |
| `.Calc` | The values of `computed.yaml`, by name |
| `markdown` | Markdown text as HTML (`{{markdown .text}}`), HTML in it drawn as the text written: in `page.html`, in the box of a template's own Markdown (*schema.json*); in a part's `part.html`, in a text's box (`floe part guide`) |
| `markdownLine` | A line of Markdown, such as a table cell, as HTML without a paragraph around it (the item is a plain `string`) |
| `markdownLabel` | A line of Markdown as `markdownLine` writes it, its links (written or found, such as a URL) as their words: a label that goes in a link of the template's own |
| `contents` | The script that marks, in the contents just before it (`<nav data-floe-look="toc">…</nav>{{contents}}`), the link to the part of the page being read: `aria-current="location"` |
| `num` | A number with its digits grouped (`{{.Calc.total \| num}}` is `1,234,567`), or rounded to significant digits (`{{.Calc.rate \| num 3}}` is `0.00648`) |
| `count` | The index of a `range`, from 0, as a number from 1 (`{{range $i, $a := .Data.asks}}Q{{count $i}}{{end}}` writes `Q1`, `Q2`…): a number in the page's text, which a reader can copy and a screen reader reads, unlike a CSS counter. It takes an `int` alone |
| `bytes` | A count of bytes in a binary unit (`{{.Calc.size \| bytes}}` is `1.5 KiB`) |
| `asset` | An image of the template's `assets/` as a data URI (`<img src="{{asset "logo.svg"}}">`) |
| `word` | A word of the template's `words.yaml` in the page's language (`{{word "status_doing"}}`) |
| `place` | In an element's start tag, names the value of the data file the element draws, for a reader to comment on it: the keys and indexes from the root (`{{range $i, $_ := .Data.done}}<li {{place "done" $i}}>`). Mark each value once, an item of a list each, and only where it is written (`{{with .Data.summary}}<p {{place "summary"}}>…{{end}}`); the title is the key `title` (`<h1{{with index .Data "title"}} {{place "title"}}{{end}}>{{.Title}}</h1>`). A part's box is marked already. Only a stored page (publish, rebuild) has the marks (`data-floe-at`): `floe render` writes none. `part.html` has none |

- Write `len`, `index` and `slice` of an item the data may leave out inside `with`, as `{{with .Data.done}}{{len .}}{{else}}0{{end}}`. An item the data leaves out is nil when the schema declares it under `properties`, a key of an object in a list too, and those three refuse nil.
- A key the schema does not declare is not there when the data leaves it out: reading it (`{{.Data.extra}}`, or `{{.b}}` in a `range`) stops the drawing with `map has no entry for key "extra"`, at `page.html`'s line and column. Declare every key `page.html` reads.
- Link to ids you write, not to those floe makes (floe gives each heading, `<h1>` to `<h6>`, that has no `id` one made of its text, as `#1-what-happens`, and `-1` to the later of two of one text: the id changes with the text).
- A page drawn from a data file holds all it shows, and its scripts cannot send what it holds out: its CSP lets it load only images, fonts and media of data and blob URIs, inline styles and scripts, Google Fonts, and libraries from cdnjs, jsDelivr and unpkg.
- `fetch`, XHR, an image from elsewhere and a form are blocked. The CSP guards against a slip, not a hostile template: use templates you trust.

## Parts in a template

A part draws an item of the data.

- `floe part list --all` lists every part, look and shared schema, with its shape. `floe part show <part>` lists on its `files:` line the files a part reads, and `floe part show <part> schema.json` prints its schema.
- A `$ref` names a part by its `schema.json`, or a shared schema by its `<name>.json`; a look has no schema for a `$ref` to name.
- The data file writes the part in its own shape (the part `text` is a plain string, `text: "…"`).

The schema names the part with `$ref`, under `properties`, `additionalProperties` (not the root's) or `items`:

```json
"fields": { "$ref": "floe:///parts/fields.json", "description": "The keys of the setting" }
```

- `page.html` puts the item where it goes, `{{.Data.fields}}`: floe checks it against the part's schema and checks, its mistakes at the data file's lines and columns, and draws it as HTML.
- A list of one kind of part names the part as its items:

  ```json
  "notices": { "type": "array", "items": { "$ref": "floe:///parts/note.json" } }
  ```

  In the data file, write each item with no `note:` key over it:

  ```yaml
  notices:
    - title: 'Backup'
      text: 'It runs at 02:00.'
  ```

  `page.html` draws them:

  ```html
  {{range .Data.notices}}{{.}}{{else}}<p>{{word "none"}}</p>{{end}}
  ```

  The `else` draws for a list left out or `[]`.
- A part is drawn from an item of the data alone, in its own shape (a `checklist` takes objects, not plain texts). `page.html` has no function that draws a part: to show a computed value or plain texts as a part, write the part's box in `page.html` (`cell` and `note`, *Statuses and cautions*) or borrow a look.

The part `text` is Markdown that stands among other parts:

- `code` and `terminal` can stand beside it: floe warns of a fenced block of code in it, to be written in `code`. A field of plain Markdown, where no code part stands, is `{"type": "string", "format": "markdown"}` instead.
- floe draws its Markdown in a box of no part (`data-floe-text`), with no background or tone of its own, so that it takes the face and tone around it.
- The theme's `markdown.css` draws its Markdown, as anywhere on the page, and floe's base sizes its headings as a template's own Markdown (*schema.json*).

An item that is a part of any kind, written as one key that names its kind (`note: …`), refers to `any.json`; a list of them, as report's sections do, refers to it as its items. Your own parts join it (`floe part guide`). In a template's root schema:

```json
"part":  { "$ref": "floe:///parts/any.json" },
"parts": { "type": "array", "items": { "$ref": "floe:///parts/any.json" } }
```

Such a value comes to `page.html` as a map of every kind: the kind written holds the part drawn, the others nil. Range over it (`{{.Data.part}}` writes the map as text, `map[asks:<nil> bars:<nil> …]`), which does nothing for an item left out:

```html
{{range .Data.part}}{{.}}{{end}}
{{range .Data.parts}}{{range .}}{{.}}{{end}}{{end}}
{{with .Data.part}}{{with .note}}<aside>{{.}}</aside>{{end}}{{end}}
```

The last draws the part only when it is a note. Test the item before its kind, as here: `{{.Data.part.note}}` fails when the item is left out.

### Looks to borrow

An element of the template borrows a look with `data-floe-look`, drawn alike in every theme (`floe part guide`, *Borrowing a look*, tells the rules). `floe part list --all` lists them.

| Look | Put it on | What it draws |
|---|---|---|
| `panel` | A box (`<section data-floe-look="panel">`) | The box most parts are drawn in. It pads nothing itself |
| `rows` | A list | The rows of `checklist` in a panel, a rule between each |
| `table` | A `<table>` | The look of `table` |
| `cards` | The element that holds the cards | Cards side by side, each a panel, numbered by their place when the element has `class="numbered"` |
| `band` | A box | A band filled with the accent, its text, links, code and focus ring in the colour on a fill: the look paints them, and pads nothing itself |
| `numbered` | An `<ol>` | Items numbered in rings joined by a line |
| `toc` | A `<nav>` of the page's contents | A quiet list of links, the one being read in the accent |
| `tags` | An element of short values | The values spaced and wrapping, in small quiet text |
| `marked` | A `<ul>` | A letter before each item as a row's mark |
| `zoom` | A box that holds a frame of `class="floe-zoom"` and nothing else (`<div data-floe-look="zoom"><div class="floe-zoom"><img src="{{.Data.shot}}" alt="…"></div></div>`) | The frame that zooms its image or svg, and its toolbar: floe puts the script that zooms into the page (`floe part guide`, *zoom*) |

- `cards`: write each card as a child of `class="card"`, a panel by `data-floe-look="panel"`, with its title in an element of `class="title"` (`<h3 class="title">` for a heading).
- The cards stand side by side in a grid: for one on a line, write `grid-template-columns: 1fr` in `page.css`, on a class of the element.
- Write each item's text of a `numbered` list in an element (`<li><p>Restart <code>api</code> now</p></li>`): text written straight in an item breaks, at each run of text, onto a row of its own.
- Start a `numbered` item with text (`<li><p><span>09:10</span> Restart</p></li>` does): a ring stands at the bottom of a first child with no text (an image, an empty block).
- A ring of `numbered` takes its colour from the tone (`data-floe-tone`: `accent`, `good`, `warn`, `bad` or `muted`, the item's own or around it) by `data-floe-mark`: `ring` rings it in the tone, `solid` fills it and the line from it (`<li data-floe-mark="solid" data-floe-tone="good">`); without the attribute the ring is the line's colour.
- Colour the rings so, not over `::before`, so that a theme that fills tones in its own colours draws them too.
- `toc` goes on `<nav data-floe-look="toc"><ul><li><a href="#one">One</a></li></ul></nav>{{contents}}`, its `#one` an id `page.html` writes, as `<section id="one">` (*page.html*). It shows on screen alone, not on paper.
- Where `toc` stands and when it sticks are the template's `page.css`: `floe template show report page.css` and `page.html` show the contents beside the sections on a wide screen and above them on a narrow one.
- `tags`: write each value in a `<span>` of its own (a line of Markdown, or a pill) in the element; a long pill wraps in it.
- A part's `looks:` takes `tags` for the part's box: take it so for a part whose box holds its values alone.
- `marked`: `page.css` writes the letter and its colour, for the list or for an item (`.done > li::before { content: "✓"; content: "✓" / ""; color: var(--good) }`, or `.no::before { content: "×"; content: "×" / ""; … }` on `<li class="no">`), the form after the `/` telling a screen reader to read no word.
- Write each item's text of a `marked` list in one element (`<li><span>…</span></li>`).

### Statuses and cautions

A status the template words itself (`{{word …}}`: a state, a severity, a kind) and a caution are drawn as parts, not borrowed as looks.

- Write a part's box in `page.html`, and its colour by `data-floe-tone` (`accent`, `good`, `warn`, `bad` or `muted`). The box then takes the colours of a band, a face or a tone around it as a part does, and is drawn as the theme draws its pills and notes.
- `page.css` places the box, as it places a part's (*page.css*).
- A status: a pill, `data-floe-part="cell"` (`<p class="status" data-floe-part="cell" data-floe-tone="good">`).
- A status the data writes in a table of its own is the part `table`'s `pills` instead (`floe part show table schema.json`): the data writes the word, and the page's language does not change it.
- A caution: `data-floe-part="note"`. Write its text in an element (`<div data-floe-part="note"><p>{{markdownLine .}}</p></div>`, `markdownLine` for text that is Markdown), its title as `<strong class="title">`.
- A note written so has none of the words off the screen that the part writes (`floe part show note part.html`).
- When no word of the note, its title or its text, says what kind of note it is, write one as `<span class="floe-hidden">…</span>` first in the box, before the title, as the part does: `<div data-floe-part="note" data-floe-tone="warn"><span class="floe-hidden">{{word "caution"}}</span><strong class="title">{{.title}}</strong><p>{{.text}}</p></div>`, `caution` a word of your `words.yaml`.
- Do not draw text a writer writes freely (a line of Markdown, a name) as a pill: it may run long, and a link in it may not read on a theme's filled pill.
- A pill keeps to one line, in a table's cell too; set `--floe-pill-wrap: normal` on an element around pills to let long ones wrap.

## words.yaml

The words the template draws itself, such as the name of a status, by language:

```yaml
en:
  status_doing: 'In progress'
ja:
  status_doing: '進行中'
```

- Each key is a language tag, and each word text. Two keys that are one tag (`ja` and `JA`, or `en-GB` and `en_gb`) MUST NOT be written.
- `{{word "status_doing"}}` draws the word in the first language the file has words of, of these: the page's `lang:` (`ja-JP`), the tag without its last subtag, one at a time (`ja`), and `en`. A page of `lang: fr` takes `en` from a file of `en` and `ja`.
- A word that language lacks stops the drawing at its `{{word}}`, naming `words.yaml`, even when `en` has it: a page of `lang: ja` stops where `ja` lacks the word. Give every language each word (a file with no `ja:` at all draws a page of `lang: ja` in `en`, and no check tells it).
- Keep an `example.ja.yaml` when `words.yaml` has `ja` (`floe template check` draws each example of your templates and parts in its own `lang:` alone): a word `words.yaml` lacks in `ja` is refused there.
- The check refuses only a `{{word}}` the example's drawing reaches: one in a branch the example does not take (an `{{else}}`, a `{{with}}` of an item it leaves out) passes it, and stops the page of a data file that takes that branch.
- In `page.html`, read such a word before the branch, `{{$by := word "by"}}`, and draw `{{$by}}` in it (the check then reaches it, and a page that does not take the branch stops there too when the word is missing), or `floe check` a data file that takes the branch, in each language.
- In a part, put the part in its examples once per branch instead (`floe part guide`, *part.html*).
- For a word picked by a value (`{{word (printf "status_%s" .Data.status)}}`), `floe check` a data file of each value, in each language.
- Check again once the words told are mended (a part's drawing, and `page.html`'s, stops at its first word missing; each part's is told together, and `page.html` is drawn only once the parts have none).

A word is text alone, and the spaces of a quoted word are kept: build a sentence around a value from two words (`issue_before: 'Issue '` and `issue_after: ''`, `'第 '` and `' 号'`), not by a branch on `.Lang`.

## page.css

`page.css` lays the page out around the parts: their places, the page's width, its header.

- floe puts it in the layer `floe.page`, over floe's base, the theme's `base.css` and `markdown.css`, the looks and the layout of the rows with a mark, and under the parts' styles and the theme's files of the parts: it does not restyle a part.
- floe scopes it, as it scopes the theme's `base.css`, as `@scope (:root) to ([data-floe-part] > *, [data-floe-text] > *)`: it reaches a part's box and a part text's box (`data-floe-text`), so that it places them, but not what they hold.
- Do not give a class of yours the name of a class on a part's box (your rule reaches that box too; `floe part show <part> part.html` shows the box's classes).
- Write the page's variables and the rules of its root on `:scope` (`:root` and `html` are outside the scope: a rule for them applies to nothing).
- Name `@keyframes`, `@counter-style` and `@font-face` with your template's name (`memo-q`, for a template `memo`): the names are the page's, not held by the scope. Of two files that make one name the higher layer wins: a part's, or a theme's file of a part, over yours, and yours over the theme's `base.css` and `markdown.css`.
- `page.css` MUST NOT hold a `}` that closes no block, an `@import` (load a stylesheet, such as Google Fonts, with a `<link>` in `page.html`), a block, string, comment or `url()` left open at the end of the file, a string that runs past its line, an escape (`\`) outside a string, a `url()` or a comment, or a `url()` that is not one address or one quoted string alone.
- Draw with the palette's variables (`var(--muted)`), so that the page follows the theme the data file picks.

### Space

- Leave `var(--floe-room)` between parts that stand one after another (in a section, in an item: `section { display: grid; gap: var(--floe-room); }`), as every place of floe's does (a theme's shadow reaches outside a box no further than that space).
- A part text's box (`data-floe-text`) stands there as a part does, and floe spaces its paragraphs and headings by the same space in it, as in the box of your template's own Markdown (`data-floe-markdown`).
- A rule for an element that is a part's box too (`ul { margin-block: 1rem }`, `figure { … }`) reaches the part: a part writes no margin of its own on its box. The element of each part's box:
  - `ul`: asks, checklist and links
  - `ol`: steps and timeline
  - `dl`: facts, keys, entries and stats
  - `figure`: chart, code, image, diff and terminal
  - `form`: tabs; `details`: details; `span`: cell
  - `div`: the others
- Do not write a list's display, marks, padding or gap, or a rule for its items (`li`, `::marker`), for a list that is a part's box: floe sets them there, and the items are out of `page.css`'s scope (*page.css*; `floe part guide`, *The CSS layers and @scope*).
- `page.css` reaches the display, the padding and the items of an element that takes the look `rows`, `table`, `cards` or `tags`.
- Do not write `display`, `gap` or `grid-template` on the items of `numbered` or `marked`, nor on the box of a `note` or of a part of yours whose `part.yaml` has `marks: box`, however it is placed.
  - Such a box is a row with a mark itself: `.caution { display: flex; gap: 0.5rem; }` puts a note's title and text in one row. The rows of `timeline` and `checklist` stand in the part's box, which `page.css` does not reach.
  - `page.css` is over `floe.marks`, so such a rule wins over the layout of the marks, and `floe template check` passes it: `grid-template-columns: 1fr` on a `numbered` item puts the ring and the line on the text.
- Size the marks with `--floe-mark` and `--floe-mark-gap` on the list (`.steps { --floe-mark: 3rem; --floe-mark-gap: 2rem; }`).
- Do not pad the rows of a box that takes the look `rows` (a padding of yours replaces the look's, which *Variables a template reads or sets* gives).
- Write `overflow-x: auto` and `contain: inline-size` in one rule under `@media screen`, in a box of yours that scrolls sideways, and fold what it holds on paper (without `contain: inline-size`, the box tells its content's width outside, and a grid or flex item around it widens to its longest line, and the page with it).
- Keep such a box out of a place whose width its content sets (an inline-block, a float, an absolute or other shrink-to-fit box, a width of `min-content`, `max-content` or `fit-content`, a table's cell of auto width, `justify-self: start`, an item of a flex row on `flex-basis: auto`), where it shrinks to its border and padding (`floe part guide`, *Scrolling boxes*).
- `chart`, `keys` and `timeline`, which lay out by their own width, shrink so in such a place too.
- On paper (`@media print`), stack parts or sections in a column of flex, not in a grid that stands in a grid: Chrome grows no row of such a grid for a box sent on to the next page, and prints what follows over it.

### The column

- floe starts every page with no margin on the body.
- An element of the class `floe-column` (`<main class="floe-column">`) is centred in a column `--column-width` wide, within `--page-pad` each side. Both stop at the parts' boxes, like `page.css`, and `page.css` wins over them even with selectors of less specificity.
- Set `--column-width` in the template's `page.css`, to any length (`:scope { --column-width: 40rem; }`) or to the palette's `--text-width` for a page of one column (`:scope { --column-width: var(--text-width); }`). Text itself takes the width of the column or the box it is in.
- A theme's palette that sets `--column-width` widens the column of a template whose `page.css` sets none. A `page.css` that sets it wins, as `report`'s does for a page with contents on screen (`@media screen { main:has(> .body) { --column-width: 100%; } }`).
- floe sets no font size, so the page's text takes the size its reader's browser sets.

These lines of `report`'s `page.css` lay out its column (`<main class="floe-column">`):

```css
main { display: grid; gap: 2.5rem; }
section > h2 { border-top: var(--rule); padding-top: var(--floe-heading-top, 1.3rem); }
.lead { color: var(--muted); font-size: 1.05rem; }
```

### Variables a template reads or sets

A template reads or sets these. `floe part guide` gives the values floe sets (*Variables floe sets*) and how a part sets `--floe-pill-wrap`, `--face` and `--on-face` (*Variables a part sets*); `--column-width` is the template's own (*The column*).

| Variable | Set in | What it changes |
|---|---|---|
| `--floe-room` | The page's root | The space between parts that stand one after another |
| `--floe-pad-block`, `--floe-pad-inline` | The page's root | A box's padding above and below, and at its sides, and the padding at the sides of a row of the look `rows` (the look `panel` pads nothing itself) |
| `--floe-row-pad` | The page's root | The padding above and below a row of the look `rows` |
| `--floe-pill-wrap` | An element around pills, in `page.css` | `normal` lets a long pill wrap in the element. floe's base resets it on what a part's box holds |
| `--column-width` | `page.css`, on `:scope` or on the column's element | The width of the column of `.floe-column` (*The column*) |
| `--face`, `--on-face` | An element that fills itself, in `page.css` | The background and the text colour of the fill (*The palette*) |

## The palette

The page's colours and faces are CSS variables that the theme's `palette.css` sets, and that the parts, the diagrams, floe's base and the template draw with. floe's `default` palette defines them all and goes into every page; the theme a data file picks sets them over it. `floe theme show default palette.css` prints them with their values.

| Variable | What it changes | Default |
|---|---|---|
| `--bg`, `--surface` | The page's background, a part's background | `#f4f3f0`, `#fff` |
| `--fg`, `--muted` | Text, faint text | `#22211f`, `#615f5a` |
| `--muted-soft` | The pale background of the tone `muted`, mixed from `--fg` and `--surface` by default; with `--muted`, the colours of that tone | `color-mix(in srgb, var(--fg) 8%, var(--surface))` |
| `--quiet` | A quiet background within a box of the surface: a table's head, a bar's track, a keycap. Mixed from `--line` and `--surface` by default | `color-mix(in srgb, var(--line) 45%, var(--surface))` |
| `--line` | Lines and borders | `#dad7d0` |
| `--accent`, `--accent-soft` | The colour that stands out, and its pale background; the colours of the tone `accent` | `#1d6670`, `#dcebec` |
| `--good`, `--warn`, `--bad`, `--good-soft`, `--warn-soft`, `--bad-soft` | Good, warning and bad, and their pale backgrounds: the colours of those tones | `#1d7542`, `#8a5a10`, `#b3261e`, `#dcefe3`, `#f6e8d2`, `#fbe5e2` |
| `--on-fill` | Text on a face filled with `--accent` or a tone's colour, such as a pill | `var(--surface)` |
| `--accent-fill`, `--good-fill`, `--warn-fill`, `--bad-fill`, `--muted-fill` | A theme's own fill for a tone (`--good-fill`), which `--tone-fill` takes; left out, the tone's `-soft` | not set |
| `--tone`, `--tone-soft`, `--tone-fill` | The colours of the tone of the element they are read in, from those above; accent's outside a tone (below the table) | built from the palette |
| `--shadow` | A colour for shadows; a box casts one only when its theme sets `--floe-shadow-color` on it (`floe theme guide`) | `rgb(34 33 31 / 0.12)` |
| `--floe-shadow-x`, `--floe-shadow-y`, `--floe-shadow-blur`, `--floe-shadow-spread` | The theme's one shadow, in px or rem | not set: no shadow (a theme of floe's that casts one sets its own) |
| `--radius`, `--radius-small`, `--radius-pill` | How round corners are: a box's, a small box's within one, and a pill's (below the table) | `20px`, `6px`, `999px` |
| `--font`, `--display`, `--mono` | The text's typeface, the headings', and the fixed-width one (below the table) | `"Hiragino Sans", "Noto Sans JP", "Noto Sans CJK JP", "Yu Gothic UI", Meiryo, system-ui, -apple-system, "Segoe UI", sans-serif`, `var(--font)`, `ui-monospace, "SFMono-Regular", Menlo, Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace, "Hiragino Sans", "Noto Sans JP", "Noto Sans CJK JP"` |
| `--code-bg`, `--code-fg`, `--code-prompt` | The background of code, a diff and a terminal, dark in floe's themes; their text; a terminal's prompt | `#1b2120`, `#e2e9e7`, `#b5e05a` |
| `--code-add`, `--code-del` | A diff's lines added and removed | `#6fcf97`, `#f2b8b5` |
| `--chart-1`, `--chart-2`, `--chart-3`, `--chart-4` | The colours of a chart's series, in order, at 3:1 at the least on a part's background | `#008fa3`, `#c2660a`, `#6157d9`, `#c8366f` |
| `--page-bg` | The whole page's background, a pattern such as squares too (`--bg` by default) | `var(--bg)` |
| `--rule` | The `border` of a rule across the page, such as between sections | `1px solid var(--line)` |
| `--text-width` | The width of a page of one column, for `--column-width` (*The column*) | `56rem` |
| `--page-width`, `--page-pad` | The column a page is centred in (`.floe-column`): its width, unless the template sets `--column-width`, and the pad each side of it, inside the column's box | `96rem`, `16px` |

- `--tone`, `--tone-soft` and `--tone-fill` take the tone from `data-floe-tone` (`floe part guide`, *Tones*). A template marks a tone so too.
- `--radius` rounds a box (a panel, a note, code, a quote), `--radius-small` a small box within one (a key, a bar, an image, code in a line), and `--radius-pill` a pill (a cell, a tab's title; a cell that wraps rounds no more than floe's `--floe-pill-end`).
- `--radius-small` and `--radius-pill` MUST each be one item: two lengths or a `/` void a bar's `rx` and a pill's `min()`. Give each a length or one function (`var()`, `calc()` and `min()`): floe counts the items alone.
- Give `--radius` one length too (`floe theme guide`, *Corners*).
- Name a face before `monospace` in `--mono` (a browser sizes text in `monospace` alone from 13px).

floe's base draws the page's background, text colour and font on its root with them (`:root { background: var(--page-bg); color: var(--fg); font-family: var(--font); }`), which `page.css` may set otherwise on `:scope`. A theme of your own may set them too (`floe theme guide`). In print, every background is kept as the screen draws it.

- Set `--face` to the background and `--on-face` to the text colour of an element that fills itself with a colour and holds text, as a band or a filled note, and paint it with them (`background: var(--face); color: var(--on-face)`): floe's base then draws the links, a line's code (framed, on no background of its own) and the focus ring in it in `--on-face`, where the accent would sink into the fill.
- Start afresh what an element that paints a light background of its own holds, and set its text colour with the background, as a quote on a band (`.quote { background: var(--surface); color: var(--fg); }` and `.quote > * { --face: initial; --on-face: initial; }`). What a part holds starts afresh on the part's own background, and the look `panel` sets its text's colour with its background.
- Write a colour set on text of no background of its own as `var(--on-face, …)`, so that it reads in a face.

## checks.yaml

Relations between items that a schema cannot say, each checked on every item of a list, or once on the whole data file:

```yaml
# a path of keys to a list (sections: every section)
- for: sections
  # the item's key to point at when it fails (optional)
  field: heading
  expr: 'item.heading != nil || len(item.parts ?? []) < 2'
  message: 'give a section of more than one part a heading'
```

- A list on the way of `for` is gone through item by item: `sections.parts` checks the parts of every section, and a failure is reported at its item.
- Without `for`, a check runs once, on the whole data file as `item` (`doc` too), and its failure has no line or column unless its `field` names a key the data writes.
- `expr` is an expr expression that must hold. It sees the list's item as `item` and the data file's items as `doc`.
- Each item it fails for is reported at its `field`, with `message` (at the item itself when `field` is left out or the item lacks it).
- Where the value there is written on one line (text or a number; not empty, `null`, a list, keys and values, or a `|` or `>` text), the mistake ends with it in quotes: `space-title.yaml:3:8: give the page a title ("   ")`.
- A `field` that names a list or keys and values is reported at the key that holds it, not at its first item (`rows:` on line 4: `rows.yaml:4:1: one row at most`).
- `message` is one text for pages of every language, told as written whatever the data file's `lang:` (`words.yaml` does not reach it).
- expr counts what one run of an expression makes against a budget of 1,000,000. Past it, expr says `memory budget exceeded`: compare items by a key, not by `toJSON` of each.
- Drawing a page MUST stay within the limits of `floe guide` (*Limits*): 512 MiB of memory for its expressions and `page.html` together, 30 seconds, 80 MiB of HTML. Do not repeat a long text for each item of a list, in an expression (`map(rows, intro + ": " + .name)`) or in `page.html`.
- A check runs only on data that passed `schema.json`: to refuse a missing key with a message of your own, leave it out of `required` and write the check here.
- An expression with a ` #` in it (expr's `#` in `filter(xs, # > 1)`) MUST be in quotes: floe refuses a `#` that begins a YAML comment where it may have cut a value short.

### The path of `for`

- The path of `for` MUST NOT go through a key the schema forbids; `field` is not checked against the schema. The schema forbids:
  - a key that an object of `"additionalProperties": false`, of a `type` that takes keys and not a list (`"object"`, `["object", "null"]`), declares neither in `properties` nor in `patternProperties`;
  - every key of a value whose `type` takes neither keys nor a list (`"string"`, `["number", "null"]`). An item of a list on the way is such a value too: where `changes` is a list of `"type": "string"`, `for: groups.changes.text` is refused.
- To check each text of such a list, end `for` at the list: with `for: groups.changes`, `item` is the text (`expr: 'item != ""'`).
- To have the path checked, write `type` on every schema on it (the root's `"type": "object"`, a list's `"type": "array"` and its items' `"type": "object"`), and close each object with `"additionalProperties": false` beside the `properties` that declare its keys, in one schema. floe follows a `$ref` (`#/$defs/…`, a shared schema) and checks the path in the schema it names as well; what `allOf` and the like hold is not read.

No other path is refused by the schema. From any of these on, the rest of the path passes unchecked:

- a value (the root too) whose schema, read with the `$ref`s floe follows from it, writes no `type`, or `type`s that together let it be keys and a list;
- a value of one of floe's `format`s with no `type` beside the `format` (a `$ref` beside it is not followed);
- a list of no `items`, or of `prefixItems`;
- an object without `"additionalProperties": false`, at a key it does not declare;
- a key that `additionalProperties` or `patternProperties` takes.

A `type` beside a `$ref` to a part is not read: the path goes on in the part's schema. `floe template check` does not check either that the value `for` ends at may be a list (`for: sections` where `sections` is of `"type": "string"`): the data is refused as the check runs, as below.

`floe template check` finds a `for` the schema forbids whatever the data, which stops every page (*Where templates are*): `checks.yaml:1:8: for sections.parts: no value the schema allows there holds parts; write a path of keys those values may hold`.

The data decides the rest, as a check runs on it:

- It refuses data where `for` ends at a value that is not a list (text, a number, `true`, `false`, or keys and values), and data where a value on the way is text, a number, `true` or `false` (`sections: intro`, for `sections.parts`).
- There is one mistake for each such value and `for` (one for two checks of the same `for`), at the value's line and column in the data file (where the value is keys and values, at the key that holds it), naming the `for` and its `checks.yaml`: `notes.yaml:4:11: for: sections.parts in checks.yaml must lead to a list, but stops at this value: mend the value, or the for`.
- A check with such a mistake does not run on the other items of that data (a part's check: of that part's value).
- The mistake stops the page of that data alone; in the template's own `example.yaml` it fails `floe template check` and stops no page.
- A value left out or `null`, at the end or on the way, counts as a list of no items.
- An item of a list on the way that is text, a number, `true`, `false` or `null` is passed over, not refused (`sections: [intro]`, for `sections.parts`).
- Mend what is wrong: the data, when the value is to be a list; the `for`, when it names a value that is not one; the schema, when it is to refuse such data itself.
- With `"type": "array"` the schema refuses it, `null` too, before the check runs, at the data's line and column (`notes.yaml:4:11: got string, want array`). With `["string", "array"]` or no `type`, and with `"type": "string"` where `for` ends, text passes the schema, and the check refuses it.

## computed.yaml

Values computed from the data, for `page.html` to show as `.Calc.<name>`:

```yaml
item_bytes: 'sum(attributes, .avg_bytes)'
storage_gb: 'item_bytes * records.in_1_year / 1e9'
```

- An expression sees the data file's items that the schema declares, and the other computed values, by name, whatever order they are written in. An item named as a function of expr (`count`, `date`, `merge`) is not seen by name.
- It is an expr expression, as in `checks.yaml` (`len(teams)`, `sum(teams, .shipped)`, `shipped > 0 ? incidents * 100 / shipped : 0`), and MUST NOT use `$env`: use the names.
- A value may be a number, text, `true` or `false`, a list or keys and values: `totals: 'map(teams, sum(.lines ?? [], .amount))'` gives a list, which `page.html` reads by `{{index .Calc.totals 0}}` or `{{range .Calc.totals}}`.
- An expression has the budget of *checks.yaml*, and one with a ` #` in it MUST be in quotes as there.
- A name MUST be one that expr and `page.html` read as one name.
- A name MUST NOT be an item of the data, a word or function of expr, or start with `_`.
- Values computed from each other in a loop (`a: 'b + 1'` and `b: 'a + 1'`) are refused. One may use another (`total: 'sum(team_totals)'`).
- A value the data cannot give (a division by zero, an item left out that the expression needs), or one that is or holds a number that is not finite, is reported at its expression, naming the data file. Give the value for an item left out with `??` (`count(prs ?? [], .state == "merged")`), and read into one with `?.` (`records?.in_1_year ?? 0`).

## Images

An image is one of the data (an item of `"format": "image"`) or one of `assets/`.

- An image MUST be a png, jpeg, gif, webp or svg file, by its name, and at most 1 MiB.
- An image of the data MUST be named by its path, relative to the data file's directory and under it (`floe part show image schema.json`).
- An image of `assets/` MUST be named by its path in `assets/`, with one `/` between names. The path MUST NOT hold `./` or `..`, and MUST NOT go under a name starting with a dot (floe does not read one: `assets/ has no ".x/a.png"`).
- `assets/` MUST hold images alone: floe refuses any other file in it.
- `floe template check` reads every image of `assets/`.
- The images `example.yaml` names are read from the template's directory: keep them in `assets/` and name them by that path (`logo: assets/logo.svg`), as an image of another name right in the directory is refused. A data file started from the example needs them beside it.

## What `floe template check` refuses

`floe template check` reads every template of yours and the parts, looks, shared schemas and themes of yours, and draws each template's `example.yaml`, and its `example.ja.yaml` when it has one, as `floe check` draws a data file, and the examples of your parts, as `floe part check` does. It prints every mistake and exits with code 1 when there is one; with none, it prints on stderr one line naming the directory it read, your templates and the examples it drew (`checked your own templates in <directory>: 1 (memo); examples drawn: 2 (memo, memo ja); your parts' examples drawn: 1 (quote)`; `none` where there is none).

A data file is checked in this order, each stage only on data that passed the one before (`floe check` runs them all):

1. The parts, looks, shared schemas, themes and templates of yours are read first.
2. The data file's YAML, and the template and theme it names.
3. The template's `schema.json`.
4. The template's `checks.yaml`, the `checks.yaml` of each part for each item it draws, and the template's `computed.yaml`, together.
5. The page drawn: each part and item of a format (images, diagrams, HTML), then `page.html`, and the page drawn as a whole.

For a template it refuses, by kind:

- a name, a link, a file or a directory that breaks the rules of *Where templates are* and *Files*, a missing `page.html`, `schema.json` or `example.yaml`, and an `example.yaml` or `example.ja.yaml` that names another template;
- a `page.html` that does not parse (a syntax mistake, an unknown function), and what html/template's escaping refuses (`ZgotmplZ` in the page drawn, where it did not take a value);
- in a `page.html`, a `data-floe-part` written as it is (not built by the template), drawn or not (in `{{if false}}`), that is not one part's name as written (*page.html*), and a `data-floe-look` that names no part or look;
- a `schema.json` that breaks a rule of *schema.json*, and a mistake the JSON Schema library reports;
- a `checks.yaml` that is not a list of checks of `expr` and `message` (and `for` and `field`), a check with an empty or missing part, and a `for` through a key the schema forbids (*checks.yaml*); a `computed.yaml` that breaks a rule of *computed.yaml*, `$env` in a `computed.yaml` expression, and an `expr` that does not parse (the expr library's words);
- a `words.yaml` that is not language tags each with names and their text, a word that is not text, two language tags that are one, and a word the example's drawing reaches that its language lacks (*words.yaml*);
- an image of `assets/` that is not one floe takes, and an `asset` that names none;
- CSS floe cannot read in `page.css` (*page.css*);
- a `--radius-small` or `--radius-pill` of more than one item in `page.css`, or in a theme or part of yours;
- a file floe cannot read as written, in any file:
  - YAML or JSON that is not UTF-8 or holds a byte order mark inside;
  - YAML that holds U+0085, U+2028 or U+2029 (read as line breaks; write `"\u2028"` in double quotes);
  - YAML over 1 MiB;
  - JSON that holds a lone surrogate;
  - YAML with a key written twice, or a key in `{ }` or `[ ]` with no value as in `{a, b: 1}`;
  - what `floe guide` (*YAML that floe reads as you meant*) says floe refuses in a data file;
- the page drawn from `example.yaml` and from `example.ja.yaml`: what the data file's items break in the schema and the checks, a `for` of `checks.yaml` that does not lead to a list in the data (*checks.yaml*), what *page.html* says the page drawn MUST NOT hold, an item of format `markdown`, `html` or `image` that is not text (a number, `true` or `null` unquoted), an item of format `html` that opens or closes an element of the page or stands in a text or an attribute.

The check tests files, names and syntax, and of values `--radius-small` and `--radius-pill` alone. It does not look at where or how the page draws what it holds. These pass with exit code 0:

- a page without `<!doctype html>`;
- a `page.css` rule that restyles nothing or breaks a layout;
- a word missing in a language the example does not use;
- a `schema.json` without `"additionalProperties": false`.
