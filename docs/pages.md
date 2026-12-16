# Writing pages

How to write a data file, the YAML that floe draws a page from with one of floe's templates or one of your own. A `diagram` part's spec is in [diagrams.md](agents/diagrams.md), and showing an HTML file or a folder as it is in [links.md](links.md); [templates.md](agents/templates.md) tells how to make a template of your own, and [commands.md](commands.md) every command and flag. Agents get a short guide of this, [guide.md](agents/guide.md), from `floe guide`, and how to write a diagram, [diagrams.md](agents/diagrams.md), from `floe diagram guide`.

## A data file

A data file names a template, and the template draws the page from its data.

```yaml
template: report
lang: en
title: 'Moving the team wiki'
eyebrow: 'Plan · 2030-04'
lead: 'The wiki moves in two weekends.'
sections:
  - heading: Steps
    parts:
      - text: |
          1. Freeze edits on **Friday evening**.
          2. Copy the pages.
      - terminal:
          shell: bash
          steps:
            - { run: 'wiki export --out pages/', out: '1840 pages written' }
      - entries:
          - title: 'Broken links'
            tags: ['120 pages', { pill: watching, tone: warn }]
            text: 'A link check runs after the copy.'
      - note: { tone: warn, text: 'Edits during the freeze are lost.' }
```

```sh
floe check plan.yaml            # prints its mistakes and warnings, or nothing
floe publish plan.yaml          # stores the page and prints its URL
floe publish --link plan.yaml   # draws it each time it is opened, reloading as the file is saved
floe render plan.yaml           # writes plan.html beside it, which opens without floe
```

[commands.md](commands.md) tells their flags.

Every data file holds these keys, which floe reads itself:

| Key | What it is |
|---|---|
| `template` | The template that draws the page (one of floe's below, or one of your own). Required. |
| `lang` | The page's language (`<html lang>`), as a tag such as `en`, `ja` or `pt-BR`. Required. The words floe and the parts draw (`required` in `fields`, the zoom buttons of a diagram, the copy button of code) and the text of a diagram follow it, English for a language they have no words of. |
| `title` | The page's title. Left out, the page's slug. |
| `theme` | The theme the page is drawn in: its colours, faces and the shape of the parts. `floe template show <template>` lists the themes on its `themes:` line: `default`, `soft`, `editorial`, `ink`, `notebook`, `retro`, `swiss`, `washi`, `aurora`, `app`, `pebble` and `cyber`. A stored page takes it as its theme when it is first stored, or later when it names another than the last publish did; a theme picked for the page in its menu on the management page stays until then. Without it, a new stored page takes the theme for new pages chosen in the management page's settings, else `default`; `floe check` and `floe render` draw it in `default`. |

The rest is the template's. floe's templates:

| Template | For | Required |
|---|---|---|
| `report` | A report: sections of parts, each with subsections one level deep | — |
| `design` | A design spec of screens: each screen's images on a computer and a phone (`pc`, `phone`, one at least) with what it is for, its notes and states, with optional users, flow, colours, type, components, words on the screens, accessibility and open questions | `goal`, `screens` |
| `prd` | Product requirements: what is built and why, the scope and its actors, functional and optional non-functional requirements by priority, each with the acceptance criteria (given, when, then) that verify it | `background`, `goals`, `scope`, `actors`, `functional` |
| `tech-spec` | A technical specification, its conclusion first: the solution, with optional sections for the data, interfaces, security, testing, rollout, monitoring, risks and open questions | `background`, `goals`, `solution` |
| `handoff` | A handoff of work or a status update, what to decide first | `date` |
| `meeting` | Minutes of a meeting, what came of it first: what was decided and the actions, each with an owner and a due date, then what was talked about | `date`, `attendees`, `topics` |
| `adr` | A decision record, one decision on a sheet | `status`, `context`, `decision` |
| `postmortem` | An incident review, written without blame | `summary`, `timeline`, `cause` |
| `runbook` | Steps to follow, with the commands to run | `steps` |
| `slides` | Slides to show one at a time | `slides` |

`floe template list` describes each, with the keys of its data file (its shape; for a `-`, read `floe template show <template> schema.json`), and `floe template show <template> schema.json` prints its keys, each described, and `floe template show <template> example.yaml` an example to start from: an item of `"format": "markdown"`, or described as Markdown, is Markdown. What a page shows beyond its keys:

- `report` takes `eyebrow` (a short line above the title) and `lead` (a sentence or two under it), both lines of Markdown: marks such as `*` and `_` are read, so write those as text in backticks (for a strikethrough, see [Writing text](#writing-text)); a bare URL or email address becomes a link, but not a URL of an IP address or localhost (`http://127.0.0.1:7325`); an image file named in them is not shown, only a data URI of a png, gif, jpeg or webp. It also takes `sections`, each a `heading` over `parts`, and `sections` of its own after the parts: subsections, each a `heading` (an `<h3>`) over `parts`, one level only. A section with subsections has a heading; a heading is never empty, so a section with none leaves the key out. A heading is a line of Markdown, as `lead` is, and its id is made of the words drawn: a mark read (`__init__`), a backslash or a character reference (`&copy;`) and a link's address change it from the words written. `toc` sets whether the page holds its contents, the sections with a heading and their subsections, beside the sections on a screen 1000px wide or more (then the page takes the whole window) and over them, the sections alone, on a narrower one; left out, a page of 4 sections with a heading or more holds them. They are not on paper. Their links go to `#section.0`, `#section.0.1` and on, by the sections' order: link to a section from elsewhere by its heading's id, which stays as before (`#1-what-happens`). In CSS write such an id as `[id="section.0"]`, as `#section.0` reads `.0` as a class.
- The keys that are not Markdown are drawn as written: tech-spec's `status`, `owner`, `reviewers` and `date`; handoff's `date`, `from`, `to`, `ref` and `who`; the part `asks`' `by`; adr's `number`, `date` and `deciders`; postmortem's `date`, `authors`, `owner` and `ref`; runbook's `owner`, `updated` and a step's `who`; prd's `status`, `version`, `owner`, `date`, an actor's `name`, a requirement's `id`, `actor` and `target`, and a term of `glossary` and `by` of `open`; meeting's `date`, `place`, `attendees` and `absent`, and an action's `owner` and `due`; design's `status`, `owner`, `date`, a user's `who`, `from` and `to` of `flow`, a screen's and a state's `name`, a colour's `name` and `value`, a type's `name` and `size`, a component's `name`, `where` and `text` of `copy`, and `by` of `open`; and the heading of a section of `more`.
- `handoff` heads the page with the counts of what is done, in progress, to decide (the questions with no `decided`) and next, and draws `asks` by the part `asks`.
- `runbook` draws a step's `who` as a badge beside its title, its `parts` (such as code that is not run and a note) between its `text` and `run`, its `run` with the copy button of `terminal`, and `rollback` in a frame of its own.
- `slides` shows each slide as tall or wide as the screen with its number and the count in the corner, and prints each on a page of its own, sideways. Its parts are as large as in `report`: zoom in with the browser to make them larger. With `direction: across`, a mouse's wheel scrolls down only, and in the management page's frame the ← → keys work once the frame is clicked.

## Parts

Each part is one key naming its kind. `floe part list` lists them with a line each and the keys each takes (its shape), and `floe part show <name> schema.json` prints the rest (its schema, as written): what each key takes, and the shape a `-` stands for. `html` takes HTML as text and has no schema.json: `floe part show html any.json` shows it.

To list things, pick the part by what the rows are:

- One line each: a Markdown list in `text`.
- A name and its longer text, which a table squeezes into a narrow column, such as requirements, risks and what is done about them, or terms: `entries`, a state in a tag.
- A decision: `decision` for one told with its reasons and the options set aside, `options` for options weighed side by side with their pros and cons, `asks` for questions put to the reader, each with its options, what is recommended and, once decided, what was, and `entries` for a run of short decisions, the pick in a tag.
- What was checked and what came of it, a survey's or a test's: `checks`, each with ok, ng or unchecked.
- How numbers move, or numbers compared: `chart`, as a line or as upright bars.
- What happened in order: `timeline`.
- Words and what they mean: a Markdown list, or `entries` when a meaning is long.
- A few short values at the top of a page: `facts`.
- Short values compared in rows and columns, such as before-and-after values in separate columns (the first column's heading empty): `table`.

The parts `report` takes in a section, with your own parts too ([parts.md](agents/parts.md)), which `floe part list` lists with these:

| Part | What it draws |
|---|---|
| `text` | Markdown, tables included; HTML in it is drawn as the text written. Strikethrough as in [Writing text](#writing-text). A fenced block of code (```` ``` ````) is drawn as plain code and warned of: write code in `code` and commands in `terminal`. An image file named in it is not shown, only a data URI of a png, gif, jpeg or webp: write images in `image`. |
| `code` | Code as it is, under its `title` (what it shows, in words) and its `file` (the file it is of), with its `lang`. `start` numbers the lines from that number; `mark` marks lines by those numbers, or by their count from 1 without `start`. A number no line has marks nothing. A button over it copies the code, without the numbers. A long line folds at the code's width, on screen as on paper, so draw no diagram or table in it with characters: write a `diagram`, `table` or `tree`. |
| `terminal` | Commands (`run`) and what they printed (`out`), at the prompt of its `shell` (`bash`, `sh`, `zsh`, `powershell`, `cmd`). floe draws the prompt, so a `run` that starts with one (`$ ls`) is refused. A button over them copies the commands, a line each, without the prompt or what they printed. |
| `table` | Rows compared both along and across, each cell short. `columns` and `rows`. A column is its title, or `{ id, title, num, pills }`: `num: true` for numbers, and `pills`, words with their tones (`{ done: good }`), for a cell of the column that is one of them, whole, to be drawn as that pill. A row is its cells in the order of the columns, or its cells by the `id`s of the columns (`{ state: done, who: walter }`): a column left out is empty, a key that is no column's `id` is refused, and a table may hold both. A cell is a line of Markdown, a number in quotes as it is drawn, or a pill `{ pill, tone }`, written as an object, not in quotes. |
| `entries` | Records one under another, each a `title` (a line of Markdown) with its `tags` beside it (each as a table's cell: a line of Markdown or a pill), its `text` (Markdown) the full width under them, and its `parts` under that, the parts `details` holds. A tag shows no column's name, so say in it what it is (`merged 2026-10-30`). Write code in `parts`, as `code` and `terminal`; a fenced block in `text` is drawn as plain code and warned of. |
| `image` | An image, such as a screenshot: its `file`, its `alt` (what it shows, in words), and a `caption` under it if you like ([Images](#images)). |
| `note`, `checklist` | A note in a tone, items ticked once done. |
| `steps` | Numbered steps, each a `title` with its `tags` under it (each as a table's cell: a line of Markdown or a pill), its `text` (Markdown) and its `state`. Say in a tag what it is (`PR #428`), and name a step in one by what stays when the steps move (`after #428`, not `after 1`): the rings are numbered anew, a tag's words stay as written. |
| `stats` | Large numbers side by side, each a `label`, a `value`, a `unit` and a `note` in its `tone`. With `from`, the number before, it is drawn as `3.1 → 1.3` with the change under it, as `-1.8` and for the better or the worse in its colour, or the same with no number: write `better: lower` or `higher` with it, which way is for the better, and `from` and `value` as digits alone in quotes, as `'-3.5'` (not `1,234` or `14.9k`). The change has as many decimals as the longer of the two, every digit of it, and no percentage, which a `note` may say. |
| `options`, `facts`, `diff`, `tree`, `links` | Options with pros and cons (each may hold `parts` under its title, the parts `details` holds, such as a picture, a diagram or code of the option, the cards on a line starting their parts and their text at one height; `recommend: true` puts the pill Recommended on an option, and `decided: true` rings the one decided under the pill Decided, the others quiet; who recommended or decided goes in its `text` or `pros`), names with values, a diff (a button over it copies the diff as written), files and folders, links. |
| `asks` | Questions put to the reader, numbered Q1, Q2 and on through the page (a question without an `id` and one `decided` counted, every `asks` going on from the one before): a `question`, its `options`, the one to `recommend` and `why`, who decides (`by`), and what was `decided`. In place of `options`, `cards` shows each option as a card (the value of the part `options`, two or more, each of its own `title`): `recommend` and `decided` name a card by its `title`, as they name an option, and a card holds no `recommend` or `decided` of its own. A question with an `id` (lowercase letters, digits and `-`, 40 at most, once a page) is answered in the Answers pane of the page in the management page, by one option, by checks when `many` is true, or by OK when it has no options; the page shows a button by it there, which opens the pane at it, and each card's Show in page brings its question into sight, opening the `details` and picking the `tabs` tab it is in, and rings it a moment (the bar's button, Answers n / m, opens and closes the pane, and its edge is dragged to widen it; beside the list the same button leads to the page whole, the pane open), and the agent reads the answers with `floe answers`. A line over the cards, the same over the comments, says how what the reader wrote stands with the agent, and under it what to do. While Waiting for answers is You tell in the settings, it counts the questions left to answer (one asked back on and awaiting its reply is not one); once every one is answered or asked back on, it says The agent has not been told yet and gives the words to tell the agent, in bold; once the agent read them, it says Waiting for the agent to reply or Read by the agent, with nothing to do. What the reader writes after that is to be told again. While it is Agents wait in the settings, a button Confirm over the cards, kept in sight as they scroll, once every question not `decided` is answered, tells the agent waiting (`floe answers --wait`) the answers are given (an answer to a question changed since counts as none); the line says then Waiting for the agent to read, with the time, and once `floe answers` read them, Read by the agent. What is written after that, as a comment, is told as under You tell. Changing or clearing an answer takes the confirming away, asked first once the agent read them, and reaches the agent only when it next reads the answers. A version published since takes it away too. Answers are kept by `id`: one to a question taken off the page stays, and comes back with its `id`. A question `decided` is answered no more. Every question has Another answer, where the reader writes an answer in their own words in place of the options (with `many`, beside the options checked), or in place of OK. After Another answer comes Ask back, where the reader asks the agent about the question in place of answering it (with `many`, the card's choice is between Answer, over the options to check, and Ask back); Send sends the one chosen: while Ask back is chosen, what is checked or written for an answer stays, dimmed, and is not sent. A question asked back counts as not answered, with a pill Awaiting a reply; the agent reads it as `query` in `floe answers` and replies with `floe answers --reply`, shown under it in the pane alone, not on the page, with a pill Replied. Answering the question, or Clear, takes what was asked back and its reply away. Each option is written once: one written twice is refused. An option or a card written the same as `recommend` takes a pill, and as `decided` a ring and a pill; one that matches none stands on a line of its own. A question decided has a pill Answered at its top right; its other options are quiet, the one recommended keeping its pill. |
| `checks` | What was checked and what came of it, in a survey or a test, in the order written, the count of each result on top. Each has a `title`, a `result` of `ok`, `ng` or `unchecked` (drawn in the page's language, such as Pass, Fail and Not checked in English), the `actual` result (Markdown), `parts` under it (what `details` holds, such as `code`), and `how` it was checked. `actual` says why for `unchecked`. For what is still to do, write `checklist`. |
| `chart` | Numbers over a row of names, as a line (`kind: line`) for how a number moves or as upright bars (`kind: bar`) for comparing them, with the numbers in a folded table. It takes a `title`, a `unit`, the names `x` in quotes, and at most 4 `series`, each a `name` and `values`, a number for each of `x`. The scale starts at 0; a line may write `min` to start it there instead, and with a value below `min` it is not used and the scale takes in 0 and every value. Bars take no `min`, which is refused as `additional properties 'min' not allowed`. Text keeps the page's size at every width: in a box under 34rem a line's end says its value alone. A name of `x` past 8rem is cut with …, and a number past 9 digits is rounded or written with an exponent; the table and the tooltip on hovering hold them whole. A tick's word says the value of its line: ticks that 5 digits could not tell apart or say draw without words. The legend names every series, one too. |
| `decision`, `fields` | A decision, the keys of a setting. |
| `timeline`, `bars`, `keys` | Dates in order, bars of values, keys to press. A bar with `of` is filled as far as its `value` goes of that whole and reads `5 / 8`, for how far a piece of work has gone; the others are shares of the largest value among them. A bar's `unit` is drawn after its value (`240 s`, `5 / 8 pages`), one bar at a time, so that bars with `of` may differ in unit; bars without `of` are compared by length, which units that differ would make meaningless. |
| `details`, `tabs` | Parts folded under a title, or shown one at a time under tabs, for things read one at a time; they hold every part but `tabs`, `columns` and `html`: a form in tabs' form would be dropped, columns would hold columns, and an `html` part's `</form>` would close tabs' form. A part laid out in cards, keys, a timeline and bars lays out by the width of its place, not the window's, and the pills of `asks` wrap there. A `script` in a closed `details` or a tab not shown runs with an element of no width. |
| `columns` | Independent blocks side by side, each with its own parts: before-and-after screens or code, data beside its reading. Each column is an optional `title` over `parts`, which hold what `details` holds. Columns are of one width, 16rem at the least, so that how many stand side by side follows the width of the page's text (five at most in `report`, three in `adr` and `runbook`), and the rest fold under them. |
| `diagram` | A diagram, checked and drawn as inline SVG ([diagrams.md](agents/diagrams.md)). |
| `script` | Something that moves ([Scripts and HTML](#scripts-and-html)). |
| `html` | HTML that goes in as it is: a key of `any.json`, not a part of its own, so it has no schema.json; `floe part show html any.json` prints `any.json`, which holds it ([Scripts and HTML](#scripts-and-html)). |

A `tone` is `accent`, `good`, `warn`, `bad` or `muted`.

## Writing text

A data file is one YAML document of keys and values, each key written once in its keys and values. One with `---` between documents, with anchors, aliases, merge keys (`<<`) or tags, or with a key written twice is refused. A directive `%YAML 1.2` is refused in the words of floe's YAML library: write none.

- In Markdown, `~~text~~` is struck through and a single `~` stays text (`2026-11-01~11-08`, `~/work`), in every key floe draws as Markdown: a text, a table's cell, a heading, a lead.
- Beside Japanese, Chinese or Korean letters, `**`, `*` and `~~` are read across a mark too, as [markdown-cjk-friendly](https://github.com/tats-u/markdown-cjk-friendly) reads them: `**「題」**に` is bold. Fullwidth letters and marks (`１`, `（`) count as such letters too. `_` and `__` are read so as well, though in a sentence they read as in CommonMark. Write a `*` meant as a mark beside such a letter or mark (`*.yaml`, `L*、`) as `\*` or in backticks, or it may pair with another and draw italics.
- Write a text value in `'…'`, or over several lines as a `|` block, whatever it holds, without judging whether it needs quotes. Inside a `|` block write the text as it is: no quotes, no escapes. Inside `'…'` only a `'` is special (written `''`); a `\` and a `"` are letters, where in `"…"` a `\` is read as an escape, mostly with no mistake (`\_` is a no-break space), so write no `"…"`. Bare stay a number, `true`, `false` and a word that starts with an ASCII letter or digit and holds ASCII letters, digits, `_`, `.`, `/` and `-` (`template: report`); write a text that reads as a number, `null` or `~` (`'1.10'`, `'0x1F'`, `'null'`, `'-'`) in quotes: bare, it is a number, or no text (`- -` is an empty item). YAML reads a `: ` as a key and its value, a ` #` as the start of a comment, a `` ` `` or `%` at a value's start as no text, and a `,` in `{ }` or `[ ]` as the end of the text. Unquoted, such text is refused in YAML's own words, which change with what it holds (`mapping values are not allowed in this context` at the second `: `, `found character that cannot start any token` at a `` ` `` or `%`).
- A comment on the line of a text value not in quotes, or right after a `|` or `>` text, is refused, in every YAML file floe reads, as it may have cut the value short (`lead: PR #100` reads as `PR`, and a `# Heading` line shallower than a `|` text's indentation ends the text). It is refused at the value's start, where it cut nothing too: a comment right after a `|` text at its key's depth, or after the `-` of the next item. One right after a `|` text with a blank line and the next item after it, or with an empty `-` after it, is not caught. If the `#` is part of the value, put the value in quotes; in a `|` or `>` text, indent the line as the text, or write the text's indentation after the `|` or `>`. Else write the comment on a line of its own before the key it is about, or, for a `|` or `>` text, on the line of the `|` or `>` (`text: | # note`), which serves where such texts follow each other too. A text not in quotes over several lines whose next line starts with `#` ends there, and the `#` line is a comment, with no mistake (`a: Plan`, `  draft`, `  #1 of series` reads as `Plan draft`): write such text as a `|` text or in quotes.
- In `{ }` or `[ ]` it is the same: a comment on the line of a text not in quotes is refused, one after a number or a quoted text, or on a line of its own, passes. A `#` that takes the `]` or `}` with it leaves the `[ ]` or `{ }` open, which YAML refuses in its own words.
- A `|` or `>` text without its indentation written takes the indentation of its first line not of spaces alone. When that line is deeper than the lines after it (a table's head row lined up, a diff's unchanged line), the text ends before the first shallower line, which is read as YAML out of the text. Most such lines are refused, in the YAML library's words for what the line holds, at that line or one after it; a line as deep as the text's key or `-` that reads as a key or an item is taken as one, with no mistake. A mistake that ends with `the | or > text above ends before this line` and how to mend it is likely this; where a mistake after a `|` or `>` text has no such words, check the indentation of the text's first line all the same. Indent the first line as the lines after it, or write the text's indentation after the `|` or `>` (`|2` for text two spaces past its key).
- A key without a value written in `{ }` or `[ ]` is refused too, as the rest of text a `,` ended (`{ label: 1,500 words }` reads as `label: 1` and a key `500 words`), and so is one with a `:` and no value after it (`{ caption: }`). A `,` in `[ ]` is not caught: `[1,500 words]` is two items.
- A file is UTF-8, without a byte order mark past its start, and without U+0085, U+2028 and U+2029, which are read as line breaks: a text that needs one writes it as an escape in double quotes (`"\u2028"`). A YAML file is at most 1 MiB (1048576 bytes): split the data of a larger page into several pages.
- To change a data file from a program, read it with a YAML library, change the values and write it out: the library quotes the text that needs it. Set it to write no anchors or aliases, and to keep non-ASCII text as it is and the keys in their order (in PyYAML: `allow_unicode=True`, `sort_keys=False`, and a Dumper whose `ignore_aliases` returns true).

## Images

In `report`, an image is a part `image` (`- image: { file: shots/list.png, alt: 'The list of pages' }`), in a section or subsection, `details`, `tabs`, `columns` or the `parts` of an item of `entries`, `checks` or `options`: its `file` is the path of the image, and its `alt` what it shows (for a screen reader, and where it cannot be shown). A `caption` is shown under the image (a line of Markdown: `caption: 'Figure 1: the list of pages'`). An image drawn smaller than its size, to fit the column, zooms as a diagram does: with the toolbar over it, Ctrl / ⌘ + wheel, a pinch or the keys `+ - 0`, and moves while zoomed by a drag or the arrow keys; the toolbar shows its buttons alone; the frame tells this in its tooltip, in a line under it while the keyboard is on it, and as its description. The images of `design`'s screens and states zoom alike. An svg with a `viewBox` alone, without `width` and `height`, has no size to zoom from, and does not zoom. A template of one's own takes an image as an item of `"format": "image"`, whose value is the path. The path is relative to the data file's directory and under it: one `/` between names, without `./`, `..`, or a `/` at either end; on Windows, also without `\`, `:` or a device's name (`NUL`, `CON`). The image goes into the page as a data URI, so that the page holds all it shows: a png, jpeg, gif, webp or svg file, by its name, up to 1 MiB. `floe publish` sends the server the images the page shows.

An image file Markdown names (`![x](shots/list.png)`) is drawn as written, and the page's CSP does not show it; only a data URI of a png, gif, jpeg or webp written in it shows. Write images in `image`.

## Diagrams

A `diagram` part, in a section or in `details`, `tabs`, `columns` and the `parts` of an item of `entries`, `checks` or `options` or of a step of `runbook`, draws a diagram from a spec written in place, checked before the page is drawn: [diagrams.md](agents/diagrams.md) tells how a spec is written.

## Scripts and HTML

- A `script` is `js`, a function the page calls with an empty element in its place and `data`, any value: `function (el, data) { … }`. A mapping in `data` comes in the order of its keys' names (write a list where the order matters), and the function runs where it stands, before the rest of the page is read. A `js` holding `</script` or `<!--` is refused; a mistake inside the function shows in the browser.
- An `html` part goes in as it is. It leaves no element open, nor closes one of the page around it (a `<b>` left open, a `</section>`), refused at the part: write each element whole. The page drawn holds no `<style>`, `<base>`, `<noscript>`, or `<meta>` but for its charset and viewport, whoever writes it, refused at the data file's `template:`: style the HTML with `style` attributes.
- The scripts of a page drawn from a data file cannot send what it holds out: `fetch`, XHR, images from elsewhere and forms are blocked by its CSP. Libraries from cdnjs, jsDelivr and unpkg, and Google Fonts, load.

## Comments

- On the management page, a page published from a data file has Comments in the bar of the page whole (under 40rem, in its menu "…"; beside the list, it leads to the page whole), with how many comments there are. Pressed, it opens and closes the pane at the comments, where Add a comment, over the cards and kept in sight as they scroll, lets the reader choose a place of the page: the box under the pointer or with the focus is outlined, and a press or Enter on it opens a card on it, headed by the start of its text, where the reader writes and sends a comment; a link pressed meanwhile chooses the place it is in, and goes nowhere. Add a comment pressed again (it reads Stop choosing meanwhile), or Escape, stops choosing; in a narrow window it closes the pane first, and the menu's Comments shows pressed meanwhile and stops it; in a wide one, closing the pane stops it. While a comment begun has words, Add a comment goes back to it rather than choose another place.
- A sent comment's card shows its words, the time it was written, Awaiting a reply or Replied with the agent's reply, and whether its place is gone from the latest version; Show in page brings its place into sight, and Delete takes it away. The agent reads the comments with `floe answers`. The line over the cards is the one over the questions (see `asks` above); on a page of no question left to answer, it gives the words to tell the agent as soon as a comment is sent, whatever Waiting for answers is.
- A page of no question shows the pane of itself only once it has a comment or one is begun. On a page with questions and comments, the bar's Answers and Comments switch the pane between them, and the one it shows closes it. A page published before comments came, or saved before its places were kept, shows Comments dimmed, which opens the pane at why: to publish it again or run `floe rebuild`; a page of too many places says it takes none. A linked page, an older version, a diff and a page opened alone take none.

## Reading mistakes

`floe check` prints the mistakes one to a line, and the exit code is 1 when there is one. A data file is checked in stages ([templates.md](agents/templates.md#what-floe-template-check-refuses)): every mistake of a stage is told at once, and a stage runs only when the one before it has none. So the shape is checked first:

```text
plan.yaml:6:13: additional properties 'colour' not allowed
plan.yaml:8:23: value must be one of 'accent', 'good', 'warn', 'bad', 'muted'
```

and once that is fixed, the checks after it:

```text
plan.yaml:8:36: write the command without its prompt, which floe draws from the shell ("$ ls")
```

- `file:line:column:` is where the mistake is: the value to change, or the key that holds it. A mistake told with `file:` alone, no line, is one of the whole file: what it lacks at the top (`tech-spec.yaml: missing properties 'background', 'goals', 'solution'`), or a check of the template's on the whole data file. Fix every mistake told, then run `floe check` again: it may tell those of the next stage.
- A mistake of YAML itself (`mapping values are not allowed in this context`) is told in the words of floe's YAML library, at the place it names, which for a `: ` in a value not in quotes is that `: `. So is a control character (`control characters are not allowed`), a nesting deeper than 10000 (`exceeded max depth of 10000`), a `{ }` or `[ ]` left open, and a surrogate escaped in double quotes, of a pair too (`"\ud83d\ude00"`: `found invalid Unicode character escape code`): write the character itself. When the place is a line after a `|` or `>` text, the text's first line may be too deep: check its indentation (see [Writing text](#writing-text)).
- A mistake of the shape (`additional properties 'x' not allowed`, `missing property 'x'`, `got string, want array`) is the template's or the part's schema refusing the data: `floe template show <template> schema.json` and `floe part show <part> schema.json` print what they take.
- A mistake floe finds as it reads a template, part, look, shared schema or theme of your own (a file it cannot read, a `page.html` that does not parse) stops every page, whether it uses that one or not (one found as a page is drawn, as a word `words.yaml` lacks, stops only that page): the mistake is told at its own file (`~/.config/floe/parts/quote/schema.json:2:1: …`), with `floe: no page is drawn until …`. `floe part check` (or `floe theme check`, the same) and `floe template check` list them.
- A mistake told once is not told again, even if many places name it.

A page holds at most 512 elements open at once, counting `<html>`, `<body>` and what its template and parts open. Past that, the page is refused with `html: open stack of elements exceeds 512 nodes`, at the data file alone, since Markdown, an `html` part, a part or `page.html` may each have gone that deep, or at the line and column of a diagram's `raw` that goes that deep by itself: nest less.

### Warnings

A page drawn may have warnings: advice on a better way to write it, which leaves the page drawn and the exit code as it is (0 when there is no mistake). They are printed after the mistakes, by `floe check`, `floe render`, `floe template check` and `floe publish`:

```text
plan.yaml:12:15: warning: this text holds a fenced block of code on its line 1, drawn as plain code: write code in a code part and commands in a terminal part, which show them under their file or prompt with a copy button
```

- A fenced block of code in a `text` part, in a section (report's and its subsections, `more` of tech-spec, prd, design, handoff, meeting, adr, postmortem and runbook, runbook's `text` of a step, and a slide of slides) or in `details`, `tabs`, `columns` and the `parts` of an item of `entries`, `checks` or `options` or of a step of `runbook`, in the `text` of an item of `entries` or `options`, and in the `actual` of an item of `checks`, is warned of: write it in `code`, or a command in `terminal`.
- A file with a mistake is not drawn, so its warnings come once its mistakes are fixed. Those of the other files drawn are told with the mistakes.
