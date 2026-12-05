# Documents in a repository

A repository with `.floe/repository.yaml` at its root keeps documents as data files and their pages, both committed, in the directories its `documents` names (`orders.yaml` and `orders.html` beside it). `floe repository render` draws the pages and `floe repository check` checks them, without the server; CI runs the check.

- Put `floe repository` before every `template`, `part` and `theme` command in such a repository: without it, floe reads and writes your own (`~/.config/floe`).
- The commands run anywhere in the repository and name the documents from its root; a data file you give them is a path from where you are.

## Change a document

1. Find `.floe/repository.yaml` at the repository's root (some searches leave out names that start with a dot).
   - None, but pages committed beside their data files: use the commands the repository's AGENTS.md, CLAUDE.md, README, CI or scripts name, in place of the commands of the steps below.
   - Neither: the document is not kept in a repository; follow *Writing a page* of `floe guide`, or *Set up a repository* when the user asks for one.
2. Run `floe repository check`. When it fails for anything you were not asked to mend, change nothing and tell the user (*When the check fails*). When it tells the page of a document you were asked to change, draw it with your change, and tell the user the page was not drawn again before you began.
3. Read the template: `floe repository template show <template> schema.json`, and `example.yaml` for a new document; `floe repository part list`, `floe repository part show <part> schema.json` and `floe repository theme list` tell what it may take.
4. Edit the `.yaml` as `floe guide` says (*The data file*, *YAML that floe reads as you meant*). Do not edit the `.html`.
5. Run `floe repository render` until it tells no mistake (*Reading mistakes* of `floe guide`).
6. Run `floe repository check`, and commit each `.yaml` with its page. When pages you did not change came out different and you changed no template, part or theme, do not commit them, and tell the user (*When the check fails*).

- To change a template's keys, change its `schema.json`, `page.html`, `example.yaml` (and `example.ja.yaml` when there is one), and `words.yaml` where the page draws a word for the key (`floe repository template guide`, *What to read*) and every data file that names it, draw, and commit it all in one change.
- In a merge conflict, settle the `.yaml` and draw again; do not mend the page by hand.
- To delete a document, delete its `.yaml` and its `.html`; to rename one, rename the `.yaml`, delete the old `.html`, and draw with `floe repository render`. Then run `floe repository check` and commit the change whole (the check does not find a page left without its data file). Add a new document before you delete the last one of a directory of `documents`, or take that directory out of `documents` (deleting its last file with `git rm` removes the directory, git keeps no empty one, and the check refuses a directory that is not there).
- A page is drawn in the theme its data file names with `theme:`, else `default`: the theme picked on the management page does not reach it, and a template has none. When the user names a theme, write `theme:` in each data file.

## Show the documents

`floe publish --link <documents>`, with a directory `documents` names, lists the pages. Do not publish a data file that names a template of the repository's: the server has the user's templates, not the repository's (`unknown template "api-spec"`).

## Set up a repository

`<documents>` below is the directory the repository keeps its documents in, which the user decides (as `docs/design`): write it in its place in each example, the setting, the commands, `.gitattributes` and the lines for AGENTS.md or CLAUDE.md alike.

```text
.floe/
  repository.yaml         the setting: floe's version and where the documents are
  templates/api-spec/     page.html, schema.json, example.yaml, …
  parts/                  parts of your own, if any
  themes/                 themes of your own, if any
<documents>/
  orders.yaml             the data file, which is edited
  orders.html             its page, which floe repository render writes
  invoice.yaml
  invoice.html
.gitattributes
```

### .floe/repository.yaml

```yaml
version: '0.7.0'
documents:
  - '<documents>'
```

| Key | What it is | How to write it |
|---|---|---|
| `version` | The version of floe that draws the pages: another floe refuses the repository before it reads anything else | What `floe --version` prints before any `+`, as a string. A floe built from its source (`0.7.0+<commit>`) is taken, and may draw a page otherwise: draw the pages with a release |
| `documents` | The directories whose `.yaml` and `.yml`, in folders too, are the documents | One or more, from the root, `/`-separated, without `./`, a last `/` or `..` (`docs/specs`). `floe repository new` does not make them. Not read: a name that starts with a dot, or a link to a directory, and what is under them (name that directory here instead) |

Both are required, and any other key is refused.

### Steps

Run these at the repository's root, where `.git` is: `floe repository new` makes the repository where it runs.

1. Make the setting and a template (with floe's templates alone, as `template: tech-spec`, leave out `template new`):

```sh
floe repository new <documents>
floe repository template new api-spec
```

2. Make the directory `<documents>` (`floe repository new` does not make it).
3. Fill in the template as `floe repository template guide` says until `floe repository template check` tells no mistake, write the documents, and draw them:

```sh
floe repository render
```

4. Check them:

```sh
floe repository check
```

5. Make CI run the check on every pull request and on every push to the branch they merge into.
   - Install floe with the command the repository's CI or README has. With none, ask the user for it, and do not make up its URL.
   - Set `FLOE_VERSION=<version>`, the one `.floe/repository.yaml` names, with no `v`, for the `sh` that runs the installer.
   - Fetch the icons of a cloud before the check (*Icons*).
6. Add to `.gitattributes`:

```text
/<documents>/**/*.html text eol=lf linguist-generated
/<documents>/**/*.svg  text eol=lf
/.floe/**             text=auto eol=lf
```

   For an HTML file written by hand in `<documents>`, add a line after these: `/<documents>/notes.html -linguist-generated`.

   Where a line there already gives these files `binary` or `-diff`, ask the user whether to take it off them: a line after it sets only the attributes it names, so their changes stay out of `git diff` (and merges, for `binary`).

7. Add to the repository's AGENTS.md or CLAUDE.md:

```markdown
The documents in <documents> are drawn by floe. To change one, run `floe repository guide` first, and commit its data file (.yaml or .yml) and its .html together. Do not edit the .html. Draw with `floe repository render`, check with `floe repository check`. Their templates are in .floe/, which some searches leave out.
```

   Where the file already has another rule for these HTML files (as one to edit them by hand), ask the user which stands before you add these lines or change that rule.

### What floe repository reads

| Reads | Does not read |
|---|---|
| The templates, parts and themes in `.floe/`; one of these directories not there is none | `FLOE_TEMPLATES_DIR`, `FLOE_PARTS_DIR`, `FLOE_THEMES_DIR`, the store, the server |
| The data files under `documents` | An HTML file with no data file, as one written by hand: it is left alone |
| The icon sets of `floe icons` (*Icons*) | Anything else out of the repository: a link out of it is refused |

### Icons

- A page drawn with AWS, Google Cloud, Azure or Simple Icons icons needs them fetched in CI too, before the check. `floe icons fetch aws` and `floe icons fetch gcp` take the newest set, which may change the pages: give `aws` its zip's URL, which holds its date, the same in CI and on each machine; keep the zips of `gcp`, whose URLs hold none, and give both zips. `floe icons fetch azure` takes the zip the user downloads after agreeing to its terms. `floe icons fetch simple-icons` takes the newest release: give it the release's zip URL, which holds its version (`https://github.com/simple-icons/simple-icons/archive/refs/tags/16.39.0.zip`).

## When the check fails

The check tells every mistake of the templates, parts, themes and documents (it draws the `example.yaml` and `example.ja.yaml` of the templates and parts too, as `floe repository template check` and `floe repository part check` do, so CI runs it alone), and a directory of `documents` that is not there in place of the documents (make it, and run the check again). Once there is no mistake, it tells each page missing or not drawn again: fix, and run it again. `floe repository render` writes no page while a data file has a mistake.

- For a document you changed, added or took away: draw again (`floe repository render`), and delete the page of one taken away.
- For one you did not touch: tell the user what the check printed, with `floe --version` and the version `.floe/repository.yaml` names, and do not guess why. It may be a floe of another version than drew the pages, or a template, part, theme or icon set changed in a pull request merged meanwhile (when the user says so, take in the latest and draw again).

To upgrade floe, write the new version in `.floe/repository.yaml` and in CI, install it, run `floe repository render` and commit the pages, in one change.
