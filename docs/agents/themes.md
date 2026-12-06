# Themes

A theme is a directory of CSS files that changes a page's colours, typefaces and the look of the parts, by setting variables and writing rules. A data file selects a theme with `theme:`, as it selects one of floe's.

In a repository with `.floe/repository.yaml`, put `floe repository` before every command of this doc and set no `FLOE_*_DIR`: its themes are in `.floe/themes`, and without it floe reads and writes your own.

## Where themes are

- A theme is a directory in your themes' directory: `FLOE_THEMES_DIR` (default `$XDG_CONFIG_HOME/floe/themes`, else `~/.config/floe/themes`), or `.floe/themes` under `floe repository`.
- `~` is your home (`%USERPROFILE%` on Windows), and floe does not expand it: set the variable to a whole path.
- `floe theme new <name>` makes the smallest one: an empty `palette.css` to fill in.
- A file directly in your themes' directory is ignored without a message.
- The name MUST be lower case letters, digits, `-` and `_`, starting with a letter or a digit, and MUST NOT be the name of one of floe's themes.
- A theme directory, and anything in it, MUST NOT be a link to a directory (a link to a file is read).
- Your themes' directory MUST NOT be the directory of your parts or templates, contain it, or be in it: floe would read the files of one as those of the other.
- A mistake in any theme of yours stops every page, whether or not the page uses that theme, until it is fixed (`floe template guide`, *Where templates are*).

### Make a theme

`floe repository` uses no server: in a repository, make the theme in place with `floe repository theme new` and check it with `floe repository theme check`. Elsewhere, make it in another directory, and move it in once it is checked (a theme half written in your themes' directory stops the server's pages):

1. Make your themes' directory if it is not there, and a directory for new themes on the same file system (so that moving the theme in is done at once), and set `FLOE_THEMES_DIR` to its whole path for each command below (in a shell that keeps no variable between commands, on each command).
2. `floe theme new harbor` makes `harbor` there.
3. Write its files (*Files*, *Variables*).
4. Run `floe theme check` until it tells no mistake, and check that the line it then prints names the other directory and `harbor` (*What `floe theme check` refuses*).
5. Write data files of `theme: harbor` that hold the parts the theme restyles (`floe template show report example.yaml` is one to start from), draw each with `floe render` (`--out-dir` names where the page goes), and open the pages, as the check does not look at them (*What `floe theme check` refuses*).
6. Move the directory `harbor` into your themes' directory, and stop setting `FLOE_THEMES_DIR`.

- Do not `floe publish` or `floe rebuild` while `FLOE_THEMES_DIR` is set to the other directory: a server running refuses it (it draws with the directories it was started with), and with none running, either starts one on the other directory.
- To change a theme you have, copy it to the other directory, change and check it there, then move the old one out of your themes' directory and this one in. Then run `floe rebuild`: a published page stays as it was drawn until then.

## Files

A theme holds these files, each optional. `floe theme show <name>` lists the files a theme reads (floe's themes too), and `floe theme show <name> <file>` prints one.

| File | What it holds |
|---|---|
| `theme.yaml` | One line of text in the key `description:`, its only key, saying what the theme is (`description: 'Black on cream, flat primaries'`): `floe theme list`, `floe theme show <name>` and the management page's settings show it as written |
| `palette.css` | The variables of the palette (*Variables*) and variables of names of your own, on `:scope`, the page's root. It goes over `default`'s `palette.css`, so it writes only what it changes; `default`'s other files (its panel, rows, table and the like) are not read under another theme |
| `base.css` | Rules for the page around the parts, its root as `:scope` (`:root` and `html` are outside the scope). They reach the page, not what a part holds (style that in the part's file) nor a text's Markdown |
| `markdown.css` | The look of Markdown (quotes, headings) wherever it stands: on the page, in a text and in what the parts hold. A rule for `p` or `ul` reaches a part's own `p` and `ul` too |
| `<name>.css` | The style of the part or look `<name>`: `panel.css` reaches the parts and looks that take the look `panel` (`floe part show <part> part.yaml` prints a part's `looks:`), `code.css` code, a diff and a terminal. It is scoped as the part's `part.css` is (*Layers*) |

- A file or directory of any other name MUST NOT be in a theme: floe refuses it, a `<name>.css` of a name that no part or look has too.
- A name that begins with `.` (`.git/`, `.DS_Store`) is skipped, neither read nor refused.

### Layers

floe puts a page's CSS in these layers, a later one winning over an earlier one whatever their selectors (an `!important` turns the order round). `floe part guide` (*The CSS layers and @scope*) says how each is scoped.

| Layer | What is in it |
|---|---|
| `floe.defaults` | floe's defaults of the variables it sets on the page's root |
| `floe.palette` | `default`'s `palette.css`, then the theme's `palette.css`, then the tones floe builds from them |
| `floe.base` | floe's base |
| `floe.theme` | The theme's `base.css` and `markdown.css` |
| `floe.looks` | Each look's `part.css`, then the theme's file of the look |
| `floe.marks` | The layout of the rows with a mark |
| `floe.page` | The template's `page.css` |
| `floe.parts` | Each part's `part.css`, then the theme's file of the part |

## Variables

A variable is set on the `:scope` of a file. The defaults below are floe's: `floe theme show default palette.css` prints the palette's, and `floe part show <part> part.css` a part's.

### Palette

Set in `palette.css`. A palette may set properties of the root too (`default` sets `color-scheme: light`).

| Variable | What it changes | Default |
|---|---|---|
| `--bg`, `--surface` | The page's background, a part's background | `#f4f3f0`, `#fff` |
| `--page-bg` | The whole page's background, a pattern too | `var(--bg)` |
| `--fg`, `--muted` | Text, faint text | `#22211f`, `#615f5a` |
| `--line` | Lines and borders | `#dad7d0` |
| `--rule` | The border of a rule across the page, such as between sections | `1px solid var(--line)` |
| `--quiet` | The quiet background within a box (a table's head, a bar's track, a keycap) | `color-mix(in srgb, var(--line) 45%, var(--surface))` |
| `--accent`, `--accent-soft` | The colour that stands out, and its pale background: the colours of the tone `accent` | `#1d6670`, `#dcebec` |
| `--good`, `--warn`, `--bad` | The colours of the tones `good`, `warn`, `bad` | `#1d7542`, `#8a5a10`, `#b3261e` |
| `--good-soft`, `--warn-soft`, `--bad-soft`, `--muted-soft` | The pale backgrounds of those tones and of `muted` | `#dcefe3`, `#f6e8d2`, `#fbe5e2`, `color-mix(in srgb, var(--fg) 8%, var(--surface))` |
| `--on-fill` | The text on a box filled with `--accent` or a tone's colour | `var(--surface)` |
| `--accent-fill`, `--good-fill`, `--warn-fill`, `--bad-fill`, `--muted-fill` | A theme's own fill for a tone: floe sets `--tone-fill` from `--<tone>-fill`, else from the tone's `-soft` | not set |
| `--shadow` | A colour for shadows | `rgb(34 33 31 / 0.12)` |
| `--floe-shadow-x`, `--floe-shadow-y`, `--floe-shadow-blur`, `--floe-shadow-spread` | The theme's one shadow, in px or rem | not set in a theme of your own: no shadow (floe's themes set their own) |
| `--radius`, `--radius-small`, `--radius-pill` | Round corners: a box's, a small box's within it, a pill's (*Corners*) | `20px`, `6px`, `999px` |
| `--font` | The typeface of text | `"Hiragino Sans", "Noto Sans JP", "Noto Sans CJK JP", "Yu Gothic UI", Meiryo, system-ui, -apple-system, "Segoe UI", sans-serif` |
| `--display` | The typeface of headings | `var(--font)` |
| `--mono` | The typeface of fixed-width text | `ui-monospace, "SFMono-Regular", Menlo, Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace, "Hiragino Sans", "Noto Sans JP", "Noto Sans CJK JP"` |
| `--code-bg`, `--code-fg`, `--code-prompt` | The background of code, a diff and a terminal (dark in floe's themes), their text, and a terminal's prompt | `#1b2120`, `#e2e9e7`, `#b5e05a` |
| `--code-add`, `--code-del` | A diff's lines added and removed | `#6fcf97`, `#f2b8b5` |
| `--chart-1`, `--chart-2`, `--chart-3`, `--chart-4` | The colours of a chart's series, in order | `#008fa3`, `#c2660a`, `#6157d9`, `#c8366f` |
| `--text-width` | The width a page of one column grows to (a template sets its column to it by `--column-width: var(--text-width)`) | `56rem` |
| `--page-width`, `--page-pad` | The width of the column a page is centred in, and the pad each side of it | `96rem`, `16px` |

### floe's own variables

A theme sets these on the element that needs them, in any file (`--tone`, `--tone-soft`, `--tone-fill`, `--floe-room` and `--floe-pill-end` are read, not set).

| Variable | What it changes | Default |
|---|---|---|
| `--floe-shadow-color` | The colour of the shadow a part's box, a look's element or a quote casts (*Shadows and space*). It reaches no element inside | `transparent` |
| `--floe-inset` | A shadow drawn within the box. `initial` clears it; `none` voids the box's shadow too | `0 0 #0000` |
| `--face`, `--on-face` | The background and the text colour of a box filled with colours of its own (*Colours*) | not set (`initial` on what a part's box holds) |
| `--tone`, `--tone-soft`, `--tone-fill` | The colours of the tone of the element they are read in (`data-floe-tone`; accent's outside a tone), which floe builds from the palette's tone colours (read them as `background: var(--tone-soft); color: var(--tone)`) | built from the palette |
| `--floe-room` | The space between parts (*Shadows and space*) | `0.75rem` |
| `--floe-pill-end` | The most a pill that wraps rounds its corners (*Corners*) | `0.75lh` |

### Padding and text size

Set these on `:scope` in `base.css`; one set in `palette.css` takes effect too.

| Variable | What it changes | Default |
|---|---|---|
| `--floe-row-pad` | The padding above and below a row | `0.4rem` |
| `--floe-pad-block`, `--floe-pad-inline` | A box's padding, and a row's at the sides | `1.1rem`, `1.3rem` |
| `--floe-text-small` | The small text of parts: a pill, a chip, a ring's number, a key, a table's heading, a term, a date, a count | `0.8rem` |
| `--floe-text-aside` | The slightly larger small text: a card's or a step's words, a note's title, a tab's name, a value's unit | `0.9rem` |

### Section headings

The template `report` reads this on a section's heading, for the side its `page.css` sets (*Layers*); floe sets none. Set it on `:scope` in `base.css`, and the other sides on `section > h2` there.

| Variable | Read in | What it changes | Without it |
|---|---|---|---|
| `--floe-heading-top` | `report` | The padding above the heading | `1.3rem` |

### Part variables

- Set a part's variable on the root `:scope` of the theme's file of that part, or of a look it takes (`floe part show <part> part.css` prints where the part sets it): a look's file reaches every part that takes the look (`marked.css` reaches `checklist` and `decision`), a part's file that part alone.
- Do not set it in a file that does not reach the part (`palette.css`, `base.css`, `markdown.css`, the file of another part): the part's own value on its root wins, and the theme's is lost without a word.
- Set a variable a part sets on elements inside it (chart's `--c` on each series, code's `--floe-code-gutter`) on that element in the part's file (`:scope .s1 { --c: … }` in `chart.css`).
- A variable a part sets from the data in a style attribute (chart's `--left`, `--right`, `--right-narrow`, code's `--digits`) cannot be set by a theme.
- A variable a part only reads may be set wherever it is inherited from.

| Variable | Set in | What it changes | Default |
|---|---|---|---|
| `--floe-mark` | The file of the part or look that draws the row | The size of a row's marker, its frame within | note `1.6rem`, numbered `2rem`, marked `1.15rem`, timeline `0.7rem`, cards `1.75rem` (a card's number) |
| `--floe-mark-gap` | The same file | The gap between a row's marker and its text | note `0.85rem`, numbered `1rem`, marked `0.3rem`, checklist `0.65rem`, timeline `0.65rem` |
| `--cards-gap` | `cards.css` | The space between what a card holds | `0.4rem` |
| `--checks-gap` | `checks.css` | The space between what an item of `checks` holds | `0.35rem` |
| `--entries-row-gap` | `entries.css` | The space between the lines of an entry's title and tags | `0.2rem` |
| `--table-head-bg`, `--table-head-fg` | `table.css` | A table head's background and text colour | `var(--quiet)`, `var(--muted)` |
| `--table-rule` | `table.css` | The rule between rows; `none` for none | `1px solid var(--line)` |
| `--tabs-picked-bg`, `--tabs-picked-fg`, `--tabs-picked-ring` | `tabs.css` | The selected tab's background, text colour and ring (a `box-shadow`) | `var(--accent-soft)`, `var(--accent)`, `none` |
| `--code-head-bg`, `--code-head-fg` | `code.css` | The heading of code, of a diff and of a terminal | `color-mix(in srgb, var(--code-fg) 5%, transparent)`, `var(--code-fg)` |
| `--code-head-add`, `--code-head-del` | `code.css` | A diff's counts on that heading | `var(--code-add)`, `var(--code-del)` |
| `--code-ground` | `code.css` | The background of the copy button | `var(--code-bg)` |
| `--chart-line`, `--chart-dash` | `chart.css` | A line's width and dashes | `2px`, `none` |
| `--chart-dot`, `--chart-dot-fill`, `--chart-dot-edge`, `--chart-dot-line` | `chart.css` | A dot's radius, fill, edge colour and the edge's width | `4px`, `currentColor`, `var(--surface)`, `2px` |
| `--chart-bar-fill`, `--chart-bar-edge`, `--chart-bar-line` | `chart.css` | A bar's fill, frame colour and the frame's width | `currentColor`, `none`, `0` |
| `--chart-ground` | `chart.css` | The background under the plot, for a box with a pattern that would run into its ticks | `none` |

## How a change takes effect

### Page and layers

- Name `@keyframes` and `@font-face` with the theme's own name, `harbor-fade` (the names are the page's: of two files that make one name, the one in the higher layer wins, *Layers*).
- Expect a theme's file of a part to win over the part's `part.css` at equal specificity, and a more specific selector to win by that (it is in the layer of `part.css`, after it).

### Page and column

- Leave `--column-width` to the template's `page.css` (a theme that sets it in its palette widens the `.floe-column` of a template whose `page.css` does not set it; where a `page.css` sets it, under a condition too, that wins; floe does not check it).

### Colours

- Set `--face` and `--on-face` on `:scope, :scope > *` and paint with `background: var(--face); color: var(--on-face)` to fill a part's root (the two variables paint nothing themselves: floe's base draws the links, a quote's text and the focus ring in `--on-face`, and a line's code on `--face` within a 1px inner ring of `--on-face`; inside a part's box they start from their Default (*floe's own variables*), so without them on `:scope > *` these sink into the fill).
- Set `--quiet` on a box painted in a background close to it, as in `.card { --quiet: var(--surface); }` in `cards.css` (`--quiet` melts into such a box).
- Name `--good-fill` and the like in `palette.css`, as in `:scope { --good-fill: #cfe8cf; }`, and read `var(--tone-fill)` in rules of your own `<part>.css`, as `:scope { background: var(--tone-fill); }` in `note.css` (`--accent-fill` is for what has no tone). floe's parts paint with `--tone-soft` and read no `--tone-fill`.
- Make a box background that lets what is under it through opaque in a band, in `band.css` (a band is filled with the accent, which would show through and sink its text; `floe theme show aurora band.css` does it for glass).

### Shadows and space

- Give a shadow its shape with `--floe-shadow-x`, `--floe-shadow-y`, `--floe-shadow-blur` and `--floe-shadow-spread` in `palette.css`, and its colour with `--floe-shadow-color` on the element that casts it, in one of two files: `:scope { --floe-shadow-color: var(--shadow); }` in `panel.css` reaches every panel, a card too, and `.card { … }` in `cards.css` the cards alone; a quote's goes in `markdown.css`.
- Give a shadow within the box with `--floe-inset`. floe's base writes `box-shadow` from the shape, the colour and the inset.
- Do not write `box-shadow` on a part's box, a look's element or a blockquote (it is written over floe's and drops the shadow and the inset).
- Keep what a box draws outside itself within `--floe-room` (a shadow, a pseudo-element standing out or an outline that reaches further meets the next box or the page's edge).
- Draw a decoration on a box that has a focus ring with `--floe-inset` or `::before`, as in `.card { --floe-inset: inset 0 0 0 2px var(--surface); }` in `cards.css` (the ring is an `outline`, and takes the place of one a theme writes).
- Leave the space between parts to `--floe-room`, which floe sets on `:root`: do not write a `gap` on the root of `cards.css` or `tabs.css` (it replaces that space between the cards, and moves a tab's panel off it).
- Do not write a word in a `content` string; use symbols (CSS text does not pass `words.yaml`, so a word stays in one language whatever the page's).

### Rows: note, numbered, timeline, marked

- Size a row's marker (the symbol of a note, the ring of numbered, the dot of timeline, the letters of `marked`) with `--floe-mark` and `--floe-mark-gap`: `--floe-mark` sizes its box, and the symbol in it keeps its `font-size` until you set one on the marker (`:scope::before` in `note.css`, `:scope > li::before` in the files of the others).
- Hide a marker with `content: none` (its column then takes no space); timeline's line goes with it, as it is drawn from the dot.
- When you paint a note's ground in its tone's colour (`var(--tone)`), give its marker and `.title` other colours: both are drawn in `--tone`.
- Do not set `display`, `gap` or `grid-template` on a row with a marker in the file of a part (`timeline.css`): floe lays the marker out in the layer `floe.marks`, under that file, so the rule wins over it without a word. In the file of a look (`marked.css`, on an element that is not a part's box, such as the `<ul>` of a template) the same rule loses to `floe.marks` and changes nothing.

### cards

In `cards.css`, `:scope` is the cards as a whole (the part's root) and `.card` is one card.

- Draw a card in `panel.css` and write in `cards.css` what differs, the background, the frame, the number (a card takes the panel too).
- Change the space between what a card holds with `--cards-gap`, not a `gap` on the card (`options` holding parts, whose rows have no gap, lose a `gap` without a word).
- Size a card's number with `--floe-mark` on `:scope.numbered`, hide it with `content: none` on `:scope.numbered > .card::before` and draw it as plain text with `--floe-mark: auto` and no background.

### table

- Set the head's background with `--table-head-bg` (it is painted on the head's row, so a gradient runs once across it; a head of a gradient or of layers of background, placed and sized, cannot be a `--face`).
- Write a heading's rule and its type (typeface, size, weight) on `:scope thead th` in `table.css`.
- Round a cell you paint and round yourself by `var(--radius)` where it meets the table's corner: on paper nothing cuts it to the frame.

### tabs

- Expect `--tabs-picked-bg`, `--tabs-picked-fg` and `--tabs-picked-ring` to paint the selected tab on screen alone (on paper every tab shows under its title).
- Expect the selected tab in a box filled with colours of its own (a band and the like) to take the box's two colours swapped, `--on-face` as its background and `--face` as its text.
- In such a box, `--tabs-picked-bg` and `--tabs-picked-fg` do not apply (`tabs/part.css` sets `--tabs-face-bg` and `--tabs-face-fg`, which win over them); `--tabs-picked-ring` still does.
- Set the shadow you give every tab title as the ring too, to have it on the selected tab (the ring is drawn over that shadow).

### code

- When you lighten code's heading, set `--code-head-add` and `--code-head-del` too (a diff's counts are drawn on it).
- To make code light, set its colours and `color-scheme` on `:scope` in `code.css` (`:scope { --code-bg: #f7f5ef; --code-fg: #2b2b2b; --code-prompt: #a8430a; --code-add: #1f7a3d; --code-del: #b3261e; color-scheme: light; }`; code's root sets `color-scheme: dark`, which draws a long line's scrollbar dark), not a light background on `:scope pre` (`--code-prompt` and `--code-add`, made for a dark ground, draw a terminal's `$`, a diff's `@@` lines and the copy button's check after copying, and sink into a light one). Pick a `--code-prompt` that `--code-bg` reads on (the language is drawn in `--code-bg` on a ground of `--code-prompt`).
- When you paint code's lines a background of your own on `:scope pre` and keep its colours, set `--code-ground` on `:scope` to the same colour and `--code-fg` on `:scope > .floe-copy` to their text's colour (the copy button stands beside `pre`: it is painted in the one and drawn in the other).
- A heading's `color` in `code.css` (`:scope figcaption { color: red; }`) paints a terminal's heading too. Set `--code-head-fg` to keep a terminal's heading fainter than code's (a terminal draws its heading faded from it).
- Write a heading's rule and its type on `:scope figcaption` in `code.css`.

### chart

- Keep a line to 3px, a dot's radius to 5px, and a dot's edge or a bar's frame to 2px (the labels are kept clear of these sizes alone: a larger one gets no more room).
- Expect a bar too thin for its frame to draw in `currentColor` with no frame, and every bar of a chart narrower than 34rem to ignore `--chart-bar-fill` and `--chart-bar-edge` (a frame there would be all of one).
- Take the series' colour as `currentColor`.

### Corners

- `--radius-small` and `--radius-pill` MUST each be one item (refused: two lengths or a `/` void a bar's `rx` and a pill's `min()`, without a word). Give each a length or one function (`var()`, `calc()` and `min()`): floe counts the items alone.
- Give `--radius` one length too (floe's parts read it as it is, but a rule of yours that reads it in `calc()` or as one corner is void).
- Make a pill that wraps round no more than `--floe-pill-end` with `min(var(--radius-pill), var(--floe-pill-end))`.
- Name corners of other shapes with variables of your own, as in `:scope { --hand: 14px 6px 12px 8px / 8px 12px 6px 14px; }`.

## What `floe theme check` refuses

`floe theme check` checks every theme of yours and the parts, looks and shared schemas of yours, as `floe part check` does. It prints every mistake and exits with code 1 when there is one; with none, it prints one line on stderr of the directories it read and the names of yours there.

For a theme it refuses:

- a name, a link or a directory that breaks the rules of *Where themes are* (your themes' directory is compared with that of your parts here, and with that of your templates by the commands that read templates: `floe check`, `floe render`, `floe template check` and `floe theme new`);
- a file or a directory of a name floe does not read (*Files*), and a file floe cannot read (a link with no target, a file without permission, a FIFO or a device);
- a `theme.yaml` that is not keys and values, a key other than `description:`, or a `description:` that is not text;
- in a CSS file: CSS floe cannot read (a block, string, comment or `url()` left open at the end of the file, a `}` that closes no block, a string that runs past its line), an `@import`, an escape (`\`) outside a string, a `url()` or a comment, or a `url()` that is not one address or one quoted string alone (`url("a.png" x)`, `url(a b)`);
- a `--radius-small` or `--radius-pill` of more than one item (*Corners*), in a theme or a part of yours.

If `theme.yaml` has a mistake, a theme is a link to a directory, or a file cannot be read, the check prints that alone: mend it and run the check again for the rest.

Of values, the check tests only those two corners, and it does not test places. A part variable set where it does not reach (*Part variables*), CSS that does nothing, and what a page shows (text that sinks into its background, a `box-shadow` over floe's), pass with exit code 0.
