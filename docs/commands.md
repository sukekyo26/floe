# Commands

Reference for every command of the `floe` binary. How to write a data file is in [pages.md](pages.md).

## Install

The [README](../README.md#install) gives the command that installs floe. Set `FLOE_VERSION` to pin a release and `FLOE_INSTALL_DIR` to change the destination (default `~/.local/bin`; on Windows, see [Windows](#windows)). The binary is verified against the release's `SHA256SUMS`.

A server or a proxy that goes silent is given up on: the installer waits `FLOE_INSTALL_TIMEOUT` seconds (default `120`; a whole number from `1` to `99999`) for an answer while nothing comes, then says what it was fetching and ends. The limit is for each request, of which there are about five (redirects count), so an install where each goes silent just short of it takes about ten minutes. The whole download has no time limit: one that is slow but still coming is not cut, and `install.sh` waits on for a server that keeps sending a byte a second or more.

## Quick reference

Flags are in each command's section below.

| Command | Purpose |
|---|---|
| `floe guide` | Print the guide for agents: how to write, check and publish a page, and where a repository's documents are told of |
| `floe skill install <agent>` | Write a skill that points the agent named to `floe guide` |
| `floe publish <data.yaml>` | Store the page drawn from a data file, or link a file or a folder in place, and print its URL |
| `floe check <data.yaml>...` | Check data files as their pages are drawn, without writing them |
| `floe render <data.yaml>...` | Write the page of each data file to an HTML file, to keep in a repository |
| `floe repository new <dir>...` | Make `.floe/repository.yaml`: this floe's version and the directories of a repository's documents |
| `floe repository render [data.yaml]...` | Write the page of each of the repository's documents, with its templates, parts and themes in `.floe/` |
| `floe repository check [data.yaml]...` | Check the repository's templates, parts and themes, its documents and their pages, writing nothing |
| `floe repository template\|part\|theme …` | The commands of `floe template`, `floe part` and `floe theme`, on the repository's `.floe/` (no `theme default`) |
| `floe repository guide` | Print how to keep documents in a repository, drawn by templates of its own and checked in CI |
| `floe rebuild` | Draw every stored page again with the templates, parts and themes of now |
| `floe template list` | List the templates |
| `floe template show <name> [file]` | Show a template: its themes and the files it reads, or one of them as written |
| `floe template new <name>` | Make a template of your own to fill in: the smallest floe takes, with a viewport |
| `floe template check` | Check the templates of your own |
| `floe template guide` | Print how to make a template of your own |
| `floe part list` | List the parts a section of floe's templates takes, or every part, look and shared schema |
| `floe part show <name> [file]` | Show a part, look or shared schema, or, for `html`, `any.json`, and the files it reads, or one of them as written |
| `floe part new <name>` | Make the smallest part of your own, to fill in |
| `floe part check` | Check the parts, looks, shared schemas and themes of your own |
| `floe part guide` | Print how to make a part, a look or a shared schema of your own |
| `floe theme list` | List the themes |
| `floe theme show <name> [file]` | Show a theme and the files it reads, or one of them as written |
| `floe theme new <name>` | Make the smallest theme of your own, to fill in |
| `floe theme check` | Check the parts, looks, shared schemas and themes of your own, as `floe part check` does |
| `floe theme guide` | Print how to make a theme of your own |
| `floe theme default` | Print the theme chosen as Theme for new pages in the management page's settings |
| `floe list` | List pages, newest first |
| `floe info <slug>` | Print a page's project, task, data file and the rest floe keeps of it |
| `floe answers <slug>` | Print, as JSON, the questions of a page and what the reader answered each in the management page; with `--wait`, once the reader confirms them; with `--reply`, keep your reply to what the reader asked back |
| `floe answers guide` | Print how to ask the user questions on a page and read their answers |
| `floe rm <slug>...` | Delete pages |
| `floe archive <slug>...` | Take pages off the lists, keeping them; they can be given back |
| `floe tag <slug>...` | Put tags on pages and take them off |
| `floe task` | Tell a project's open tasks and pages' task, category and pin; put pages on a task, pin them, or change a task |
| `floe task guide` | Print how to read the task list, put pages on a task and change a task |
| `floe serve` | Run the server in the foreground |
| `floe stop` | Stop the background server |
| `floe diagram render <spec.yaml>...` | Check diagram specs and print them as inline SVG |
| `floe diagram inspect <spec.yaml\|data.yaml>...` | Check diagrams, of specs or of data files, and print where each part went |
| `floe diagram example [kind]` | List the example specs, or print one |
| `floe diagram guide` | Print how to write a diagram, by hand or as a graph |
| `floe icons fetch <set> [zip-or-url...]` | Keep an icon set (`aws`, `gcp`, `azure`, `simple-icons`) for the `icon` parts of diagrams; `lucide` is built in |
| `floe icons search <set> <word>...` | List the icons of a set, `lucide` or a fetched one, whose name contains every word, or a short name such as `alb` |
| `floe completion <shell>` | Print the completion script for a shell (Cobra builtin) |
| `floe licenses` | Print the license notices of floe and of the code built into it |
| `floe version` | Print the version (also `floe --version`); a floe built from a checkout adds the commit after a `+` (`<version>+<commit>`, the commit's first 12 hex digits, with `.dirty` after them when the tree had changes) |
| `floe help [command]` | Print help (Cobra builtin) |

---

## `floe guide`

Print the guide for agents, [guide.md](agents/guide.md): how to write, check and publish a page, pick the template and the parts, write YAML that floe reads as meant, and read its mistakes; for a document a repository keeps, it points to `floe repository guide`. It is a summary of these docs, for an agent to read before it writes a page. Its Tasks section points to `floe task guide`; its Ask after publishing, which has the agent ask the user, in a dialog of choices, which task to put each new page on and under which of its categories, is printed only when Put pages on tasks is on in the management page's settings, which it reads from the store the other commands send to (`FLOE_DIR`) without starting the server. With no store to be had (`HOME`, `USERPROFILE` on Windows, not an absolute path and no `FLOE_DIR`) it prints the guide without that part; a `settings.json` that cannot be read, or a `FLOE_DIR` that cannot be used, is refused as `floe theme default` refuses it. It takes no arguments.

## `floe skill install <agent>`

Write floe's skill, `floe/SKILL.md`, where the agent named reads the skills of all your projects; `floe skill install --help` lists the agents and their places. The skill only tells the agent to run `floe guide`, so it stays right when floe is upgraded. It prints `made <path>`, the path written to, links followed. A `SKILL.md` that is this floe's is left as it is, which it says: `<path> is this floe's skill already`. Another is kept and refused (exit code 1, `pass --force`), and `--force` writes this floe's over it and says `replaced <path> with this floe's skill`. A link named `floe` is followed only to a directory named `floe`, and one named `SKILL.md` only to a file named `SKILL.md`, as `floe render` follows a page's link only to a `.html` file. With `CLAUDE_CONFIG_DIR` set, `claude` writes under it; a directory there that cannot be used is told for the setting, a file under it at its own path.

## `floe publish <data.yaml>` / `floe publish --link <file|folder>`

Draw the page of a data file with the template it names, store the page as it was drawn, and print its URL (`http://127.0.0.1:7325/a/<slug>/`) on stdout, and the warnings of the page drawn on stderr, as `floe check` prints them; and, when the page is new or its project changed, a line of stderr that says it: `page in project floe`, or `page in no project`. If the server is not running, it is started in the background first. A new slug is also opened in the browser (`$BROWSER`, else `open` on macOS, the default browser on Windows, else `wslview` or `xdg-open`); a republished one is not, because the open tab reloads itself. Read the pages in a recent Chrome, Safari (26 or later) or Firefox (147 or later).

Pages are drawn from data files (`.yaml`, `.yml`); [pages.md](pages.md) tells how to write one. The data file is copied to `<slug>/source-<id>/data.yaml` under `FLOE_DIR`, with the images it shows at the paths it names them by; take it back from there if the original is lost. Each publish writes a new copy and then removes the one before, so a publish that fails leaves the page as it was. A relative path is resolved against the working directory.

The stored page stays as it was drawn: changing the template, a part or a theme changes it only when `floe rebuild` draws it again. A stored page has one theme. A new page takes `--theme`, else its data's `theme:`, else the theme for new pages chosen in the management page's settings, else `default`; choosing another theme for new pages changes the pages stored from then on only. A theme picked for the page in its menu on the management page (Theme) becomes its theme and draws its last version again at once. A publish changes the page's theme only when its `--theme`, else its `theme:`, names another theme than the last publish did: publishing the same again keeps the theme picked. Another file, such as an HTML file, is not stored: link it with `--link` to show it as it is.

A publish to a page whose `answers.json` (the reader's answers to its questions and comments on its places, with the replies to them, `<slug>/answers.json` under `FLOE_DIR`) was broken by hand is refused, saying what is wrong in it: mend that file or delete it (deleting it drops the page's answers, comments and replies).

The server draws each page in a process of its own, which may hold up to 512 MiB of memory and take up to 30 seconds for a page, counted from when the process takes the page, not while it starts, and refuses a page larger than 80 MiB as `floe check` does: past any of these, the page is refused at its data file (`page.yaml: drawing it needed more than 512 MiB of memory, …`, `page.yaml: drawing it took more than 30 seconds, …`, `page.yaml: the page drawn is 96 MiB, over the 80 MiB a page may be, …`), and the server serves on. So is a linked data file's page when it is opened, a page drawn in a theme picked for it, and a page `floe rebuild` draws again. Drawing in that process makes publishing, and opening a linked data file's page, about 0.1 seconds slower.

### Flags

| Flag | Description |
|---|---|
| `--link` | Register the file or folder in place: an HTML file is shown as it is, a data file is drawn each time its page is opened, a folder lists the HTML files under it (see [links.md](links.md)). |
| `--slug <name>` | The URL name: 1 to 64 lowercase letters, digits and hyphens, starting and ending with a letter or digit. Defaults to the slug of the file's own page, else the file name; a linked `index.html` takes the name of its directory. |
| `--title <text>` | The title in the list. Defaults to the data file's `title:`, or a linked file's `<title>`, else its first `<h1>`, else the slug. |
| `--description <text>` | A description shown in the list. |
| `--theme <name>` | The theme to draw the page with, its palette and the parts' shape, over the data file's `theme:`. It becomes the page's theme when it names another than the last publish's `--theme` or `theme:` did; else the page keeps its theme, one picked on the management page too. Refused with `--link` of an HTML file or a folder, which are shown as they are. |
| `--force` | Replace another file's page, or a link to another file, keeping nothing of the old one, not even a page's earlier versions. |
| `--move-project` | Put the page in the project of the directory `floe publish` runs in, though it is in another; without it a page keeps its project. Refused with `--link` (flags that exclude each other), and where that directory has no project (the mistake says to run it in the repository the page is about); the project is not set from a name. |

### Projects and overwriting

A new page is in the project it is first published from. The project is named after the git repository `floe publish` runs in: the repository name in `origin`'s URL if it has one, else the repository's directory name (a worktree joins its main checkout). Outside a git repository, it is the name of the directory it runs in. Where the data file is does not matter. `floe publish` says the project the page is in after its URL, on stderr (`page in project floe`; `page in no project`), when the page is new, or its project changed (it replaced another file's with `--force`, or was emptied of its project); a republish that keeps the project says nothing. A `--link` is in the project of its file's directory (for a folder, the folder itself), not of where `floe publish` runs, and is told so as a page is.

- A page belongs to its data file: the file's repository and its path from the repository's root, else its real path, whatever directory it is published from. `docs/plan.yaml` is one file whether it is published from the repository's root, from `docs`, from another worktree or from outside the repository, and publishing it again keeps the page's project, unless `--move-project` is given. Repositories are told apart by name: two clones of one `origin` share a page, and so do two repositories of one name.
- The same slug from the same file overwrites the page. stderr says so (`updated "plan" (last updated …, title "…")`). If the title changed, a warning says from what to what. The exit code stays 0.
- The slug of another file's page is refused unless `--force`. `--force` starts the page afresh: nothing of the old one is kept. `--force` drops the page's history: its versions, its pinned title, tags, favourite and task. A page stored before floe 0.1.0 does not say which file it is of, so its slug is refused unless `--force` from any file, its own too. To move a data file or rename it and keep its page's URL, publish it with `--force`. Without `--slug`, `--force` replaces only the page at the file's name, when the file has no page of its own.
- A page renamed on the management page (`o` to `d`) is its file's still: publishing that file again without `--slug` writes to `d`. Another file publishing to `d` is refused unless `--force`. Of two pages of one file, which publishing it with another `--slug` makes, the one at the file's name is written to, else the first by slug: `floe rm` the one you do not want.
- A page and a link cannot take each other's slug, even with `--force`: `floe rm` it first.
- A republish keeps the page's project (unless `--move-project` is given: it puts the page in the project of the directory `floe publish` runs in, as a new page's is named, to mend a page that went into the wrong project; not with `--link`, and not where that directory has no project: run it in the repository the page is about. It takes the page off its task, as a task is of its project: publish says so after the URL (`page in project app, off task #9`), and `floe task --slug <slug> --task <ID>` puts it on one again), what was set on the management page (title, favourite, tags), the description and the creation time. `--title` and `--description` override them. A project emptied on the management page comes back to the one published from. An archived page comes back to the lists.
- A republish of the same content, with another theme or not, draws the page again, but its update time and its place in the list stay; other content moves them up. A linked file is listed at the later of the file's time and when it was linked, so that linking it again brings it up. A folder's row shows no time; its place in the list is by the time it was linked, linking it again included.

### Linked files

`--link` registers a file or a folder where it is, instead of storing a page; [links.md](links.md) tells how each is shown.

- Only a regular `.html` or `.htm` file, a data file (`.yaml`, `.yml`) or a folder can be linked. A data file is checked as `floe check` checks it, and refused with its mistakes.
- Refused: a hidden directory right under your home (settings and keys live there), and a file or folder in one; a file directly under `/` or under your home itself, and those two as folders, as the whole directory would be served; `--theme` with an HTML file or a folder.
- A link without `--slug` reuses the slug of the same file (the one at its name first), else takes the first free one of `name`, `name-2`, `name-3` …; a folder in a repository is named by its project and its place in it (`api-docs-docs`), so that folders of one name in several repositories differ by their URL, and a folder outside one by its name (`handbook`). The same slug for another file is refused unless `--force`. Linking the same file again, from any directory, keeps the link's project, as a page's.

---

## `floe check <data.yaml>...`

Check each data file as its page is drawn: its YAML, its template and theme, the template's schema, its checks and computed values, and the page drawn. A page that names no theme is drawn in `default`, not in the default theme of the store's settings. A relative path is resolved against the working directory.

- The mistakes of every file are printed as `file:line:column: message` (`file: message` for one of the whole file), in the order the files were given (exit code 1): every mistake of a stage of the checks at once, a stage running only when the one before it has none. [pages.md](pages.md#reading-mistakes) tells how to read them.
- The warnings of the pages drawn, advice on a better way to write them, are printed after the mistakes as `file:line:column: warning: message`; they leave the exit code as it is. [pages.md](pages.md#warnings) tells them.
- Nothing is printed when every file is right and has no warning (exit code 0).
- Nothing is written, and the server is not started, so a repository's CI can run it over its data files.
- Drawing may hold up to 512 MiB of memory, and take up to 30 seconds for each file. Past either, floe stops and says so at the file it was drawing (`file: drawing it needed more than 512 MiB of memory, …`, `file: drawing it took more than 30 seconds, …`, exit code 1), without the mistakes of the files before it. A page that repeats a long text for each item, in an expression or in `page.html`, needs that much. A page drawn larger than 80 MiB of HTML is refused at its data file too (`file: the page drawn is 96 MiB, over the 80 MiB a page may be, …`).
- A file that is not a data file (`.yaml`, `.yml`) is refused.
- A data file named twice (by two globs, or through a symlinked directory) is checked once, and told by the path it was first given as. Names that differ only in case are two names, even on a file system that ignores case.

## `floe render <data.yaml>...`

Draw each data file and write its page to `<name>.html`, beside the data file, so that a repository keeps the data file for agents to read and edit, and its page for people to read. The page is the one the management page downloads, but for where each value is in the data file (`data-floe-at`), which a stored page alone names: it opens without floe, what it shows is in it (images, the diagrams' style and zoom), and its CSP, which keeps its scripts from sending what it holds out, is in a `<meta>`.

```sh
floe render docs/spec.yaml                 # writes docs/spec.html
floe render docs/*.yaml --out-dir site     # writes site/<name>.html
floe render --check docs/*.yaml            # in CI: fails when a page was not written again
```

| Flag | Description |
|---|---|
| `--out-dir <dir>` | Write the pages in this directory, made when missing, instead of beside each data file. |
| `--check` | Write nothing: print each page that is missing or is not what its data file draws (exit code 1; `floe render` without `--check` writes them), or, when every page is, only the warnings of the pages drawn (exit code 0). |

- A page is written only when it changes, and its path is printed; running it again does nothing.
- The warnings of the pages drawn are printed on stderr as `floe check` prints them; they leave the exit code as it is.
- A page there is written over: keep the pages in version control to get one back.
- The mistakes are printed as `floe check` prints them, and nothing is written until all are fixed (exit code 1). Nothing is written either when two data files would write the same page (`a/spec.yaml` and `b/spec.yaml` with one `--out-dir`, or `spec.yaml` and `spec.yml`).
- Nothing is published, and the server is not started.
- Drawing is held to 512 MiB of memory and 30 seconds a file as `floe check`'s is, the memory of the pages together, as all are drawn before any is written: render fewer files at once when it stops for memory.
- A page depends on the floe, the templates and the icons that draw it: in CI, use the floe version and the templates the pages were written with, and write the pages again when you upgrade. [repository.md](repository.md) tells how to set a repository up.
- A `script` of the page runs without the sandbox of the server's pages when the file is opened; its CSP still cuts off `fetch`, XHR, images from elsewhere and forms. A link between pages (`/a/<slug>/`) does not work in a file: link the files relatively.

## `floe repository`

The commands of a repository's documents ([repository.md](repository.md)). Each but `new` and the guides works in the repository of the working directory: the directory at or above it that holds `.floe/repository.yaml`, looked for no higher than the one that holds `.git`. They read the templates, parts and themes in `.floe/` alone, not `FLOE_TEMPLATES_DIR`, `FLOE_PARTS_DIR` nor `FLOE_THEMES_DIR`, use no server and no store, and read and write nothing out of the repository but the icon sets of `floe icons` (a link out of it is refused). They refuse a repository whose `version` is not this floe's (the part of `floe --version` before a `+`), before they read anything else.

- `floe repository new <dir>...` writes `.floe/repository.yaml` in the working directory: `version`, this floe's, and `documents`, the directories given, from the root and `/`-separated (`docs/specs`; `./docs`, `docs/` and `..` are refused). It makes no directory: make the documents' directories. With a repository here or above, nothing is written.
- `floe repository render [data.yaml]...` draws each data file given, else every `.yaml` and `.yml` under `documents` (not under a name that starts with a dot, nor under a link to a directory), and writes its page beside it, as `floe render` does. The documents are named from the root, wherever it runs.
- `floe repository check [data.yaml]...` does what `floe repository template check` does (drawing the examples of the templates and parts in `.floe/`), then checks the documents and their pages as `floe render --check` does: every mistake together, and, once the documents have none, each page missing or not drawn again; exit code 1 when there is one. An HTML file with no data file is left alone.
- `floe repository template …`, `floe repository part …` and `floe repository theme …` are the commands of `floe template`, `floe part` and `floe theme`, on `.floe/templates`, `.floe/parts` and `.floe/themes` (one not there is none). `floe repository theme` has no `default`, which reads the store.
- `floe repository guide` prints [repositories.md](agents/repositories.md) whole: how an agent changes a document, and how to set a repository up so that CI checks them. It and the `guide` of `template`, `part` and `theme` print out of a repository too, of any version.

## `floe rebuild`

Have the server draw every stored page again from the copy of its data file and images, with its templates, parts and themes of now, and keep the page where it changed, or where its stored page is gone. Run it after you change a template, part or theme of your own, or upgrade floe.

- It prints the URL of each page that changed, a line each, and then on stderr how many pages it drew again: `drew 2 page(s) again: 1 changed, 1 the same`, with `, 1 kept the page it had` when a page no longer draws. Every page that changes is printed, all of them after an upgrade that changes every page.
- A page's version and the time `floe info` and `floe list` print are those of its last publish: `floe rebuild` leaves them.
- A page that no longer draws keeps the page it had, and its mistakes are told (exit code 1), at the copy of its data file as it was published. The line that says it keeps the page it had names the data file it was published from (its path in its repository, or its real path): fix that file (`floe check` tells where in it now) and publish it again, or fix the template, part or theme it is drawn with and run `floe rebuild` again, or, for a mistake of its theme, choose the page another theme (Theme in its menu on the management page). A page whose copy's data file or page cannot be read, or whose page cannot be written, is told so without that advice. One past the memory or the time of a page (see `floe publish`) is told so, and the other pages are drawn on.
- Stopping the command (Ctrl+C) stops the drawing: the pages not drawn again yet keep the page they had. Run it again to draw them.
- Linked files are drawn each time they are opened, and are left alone.
- The server is started when it is not running.

---

## `floe template list`

Print the templates, floe's and your own, one per line in four tab-separated columns: the name, where it is (`floe`, or the directory of a template of your own), its shape (the keys of its data file, below) and the description of its `schema.json`. A template of your own hides floe's of its name. [templates.md](agents/templates.md) tells how templates are written.

## `floe template new <name>`

Make the template `<name>` in `FLOE_TEMPLATES_DIR`: a `page.html`, a `schema.json` and an `example.yaml`, the smallest that `floe template check` takes, to fill in. The `page.html` also holds a viewport `<meta>`, so that a phone draws the page at its own width. It prints `made <path>`, the directory it made, then `next: read floe template guide; floe template show report page.html prints floe's own to start from`. Under `floe repository` it names `floe repository`'s commands.

- A name is lower case letters, digits, `-` and `_`, starting with a letter or a digit.
- Nothing is written over: with anything of that name there, the command stops and makes nothing (exit code 1).

## `floe template check`

Read the templates in `FLOE_TEMPLATES_DIR` with the parts and themes of your own, as `floe part check` does, then draw the `example.yaml` of each template of your own, and its `example.ja.yaml` (the same written in Japanese, which the management page's help draws when it is in Japanese) when there is one, as `floe check` draws a data file, and the examples of your parts, as `floe part check` does.

- The mistakes are printed (exit code 1): those of the files, and the examples drawn once the files have none; then the warnings of the examples drawn. When there is no mistake, it prints on stderr one line of the directory read, the templates of yours checked there and the examples it drew, its templates' and your parts' apart, a Japanese one as `<name> ja`, or none (exit code 0): `checked your own templates in /home/u/.config/floe/templates: 1 (memo); examples drawn: 1 (memo); your parts' examples drawn: none`.
- A file floe does not read in a template (a `template.yaml`, say) is refused: a template holds `page.html`, `schema.json` and `example.yaml`, and `page.css`, `computed.yaml`, `checks.yaml`, `words.yaml`, `example.ja.yaml` and `assets/` if it likes.
- Drawing is held to 512 MiB of memory and 30 seconds an example, a template's or a part's, as `floe check`'s is: past either, floe stops and says so at the example it was drawing (exit code 1).

[templates.md](agents/templates.md) tells what each file holds.

## `floe template guide`

Print how to make a template of your own, [templates.md](agents/templates.md), whole: its files, what each holds and what floe checks. It is the doc itself, for an agent to read before it writes a template. It takes no arguments.

## `floe part list`

Print the parts a section of floe's templates takes (the keys of floe's `any.json`, and your own parts, which join it), one per line in four tab-separated columns: the name, where it is (`floe`, or the directory of one of your own), its shape and its description. `html` takes HTML as text and has no `schema.json`: `floe part show html any.json` prints `any.json`, which holds the key `html`. Your own parts join `any`, but `floe part show any any.json` prints floe's `any.json` as it is written.

The shape is what a value of it is written as: its keys, by name; `[] ` before those of a list's items; `one of ` before keys of which exactly one is written; the name of the format (`markdown`, `html`) or of the floe part it is; or `-`, which the list does not tell: `floe part show <name>` (`template show`, `theme show`) names in its `files:` line what to read, `floe diagram example <kind>` prints an example, and `floe diagram guide` says how to write a diagram. A template's shape holds `template`, `lang`, `theme` and `title`, which every data file may write.

With `--all`, print every part, look and shared schema, floe's and your own, that a `$ref` of your own schema can name, in the same columns (where it is: `floe`, or the directory of one of your own). `html` is not among them, as there is no `floe:///parts/html.json`.

## `floe part new <name>`

Make the part `<name>` in `FLOE_PARTS_DIR`: a `schema.json`, a `part.html` of its box and an empty `part.css`, the smallest that `floe part check` takes, to fill in. It prints `made <path>`, the directory it made, then `next: read floe part guide; floe part show note part.html prints floe's own to start from`. Under `floe repository` it names `floe repository`'s commands.

- Nothing is written over: with anything of that name there, the command stops and makes nothing (exit code 1).

## `floe part check`

Read the parts, looks and shared schemas in `FLOE_PARTS_DIR` and the themes in `FLOE_THEMES_DIR`, over floe's own, and print every mistake of them (exit code 1), a shared schema's too, checked from its root whether a schema names it or not. With parts of your own, it compiles floe's templates with them too, and draws the `example.yaml` and `example.ja.yaml` of each that has them with floe's templates (a mistake of one is told at it). When they are right, it prints on stderr one line of the directories read, the names of yours there and the examples it drew, a Japanese one as `<part> ja`, or none (exit code 0): `checked your own parts in …/parts: 1 (quote); examples drawn: 2 (quote, quote ja); your own themes in …/themes: none`. `floe theme check` does the same: a theme's `<part>.css` needs its part, so parts and themes are checked together.

[parts.md](agents/parts.md) tells what a part holds, and [themes.md](agents/themes.md) what a theme holds.

## `floe part guide`

Print how to make a part, a look or a shared schema of your own, [parts.md](agents/parts.md), whole: their files, the functions of `part.html`, the CSS layers and what floe checks. It is the doc itself, for an agent to read before it writes a part. It takes no arguments.

## `floe theme list`

Print the themes, floe's and your own, one per line in the same four tab-separated columns as `floe part list`: the name, where it is (`floe`, or the directory of a theme of your own), its shape, `-`, as nothing is written as a theme's value, and its description, its `theme.yaml`'s `description:`, empty without one.

## `floe theme new <name>`

Make the theme `<name>` in `FLOE_THEMES_DIR`: an empty `palette.css`, the smallest that `floe theme check` takes, to fill in. It goes over floe's `default` palette, which `floe theme show default palette.css` prints, so it writes only what it changes. It prints `made <path>`, the directory it made, then `next: read floe theme guide; floe theme show default palette.css prints floe's own to start from`. Under `floe repository` it names `floe repository`'s commands.

- Nothing is written over: with anything of that name there, the command stops and makes nothing (exit code 1).

## `floe theme check`

Do what `floe part check` does: a theme's `<part>.css` needs its part, so parts and themes are checked together. The same mistakes are printed, with the same exit code.

## `floe theme guide`

Print how to make a theme of your own, [themes.md](agents/themes.md), whole: its files and the rules floe checks them by. It is the doc itself, for an agent to read before it writes a theme. It takes no arguments.

## `floe theme default`

Print the name of the theme chosen as Theme for new pages in the management page's settings, which a page that names no theme takes when it is first stored, or nothing when none is chosen (`default` then). Choosing `default` prints `default`. It reads `settings.json` of the store (`FLOE_DIR`) without starting the server, the store the other commands send to. A `settings.json` whose JSON floe refuses is told with how to mend it: ask the user to choose a setting again in the management page's settings, which writes the file anew.

## `floe template show <name> [file]` / `floe part show <name> [file]` / `floe theme show <name> [file]`

Print a template, a part (a look or a shared schema too) or a theme, floe's or your own, to read before writing with it or copying from it: its name and description, where it is and the files it reads (`files:`), not what they hold.

- With a file named after (`floe part show code part.html`), print that file alone, as written but the byte order mark at its start: floe's parts show how `part.html` uses `{{copyButton}}` and the other functions. A file it does not read is refused with the files it does.

| Of | Also prints | The files, in the order of `files:` |
|---|---|---|
| A template | The themes a data file may pick (`themes:`) | What a data file may hold (`schema.json`, `checks.yaml`, `computed.yaml`) and `example.yaml`, then `page.html`, `page.css` and `words.yaml`. Not `assets/`, its images |
| A part | The looks it takes | `schema.json`, `checks.yaml`, `part.yaml`, `part.html`, `part.css`, `words.yaml`. The CSS of the looks it takes is the looks' own: `floe part show panel part.css` prints it |
| A look | The looks it takes | `part.yaml`, `part.css` |
| A shared schema | — | `<name>.json` |
| A theme | — | `theme.yaml`, `palette.css`, `base.css`, `markdown.css`, then the CSS it gives each part or look, by name |

---

## `floe list`

Print the pages, newest first, as the server lists them (it is started when it is not running). Each line holds four tab-separated columns: the update time (local, `YYYY-MM-DD HH:MM`), the slug, the title and the linked path (empty for a stored page). Archived pages are left out; `--archived` lists them too, with a fifth column on every line: `archived`, or empty.

## `floe info <slug>`

Print the page as the server keeps it (it is started when it is not running), and write nothing: a tab-separated name and value a line, the same 14 names in the same order each time, an empty value for none. Text values are quoted as Go quotes them, but with a space such as a full-width space written as it is (`title`, `project`, `task`, `category`, `repository`, `source`, and each of `tags`, one after another with a space); `slug`, `url`, `kind`, `pinned`, `archived`, `version` and `updated` are not. `project` is empty for a page of no project and, unquoted, is what `--project` of `floe task` takes. `kind` is `data`, `link` or `folder`. `source` is the data file's path from the root of `repository`, or its real path when `repository` is empty, or the linked file's or folder's real path. `version` is empty for a link. `updated` is the time, local, as `floe list` prints it, of the page's last publish: `floe rebuild` leaves it. An archived page is told too, with `archived true`; a slug of no page is refused.

```text
$ floe info design-notes
slug	design-notes
title	"Design notes"
url	http://127.0.0.1:7325/a/design-notes/
kind	data
project	"floe"
task	"#130"
category	"designs"
pinned	false
tags	"plans" "cli, api"
archived	false
repository	"floe"
source	"docs/design-notes.yaml"
version	3
updated	2026-11-15 10:20
```

## `floe answers <slug>`

Print, as JSON, the questions of the page's last version and their answers, writing nothing but that it read the answers it printed, which the Answers pane shows (the server is started when it is not running). A question is an item of the part `asks` with an `id`, in the order the page shows them; the reader answers it in the Answers pane of the page in the management page. A slug of no page is refused, and so is a page whose `answers.json` was broken by hand: mend that file or delete it (deleting it drops the page's answers).

| Key | Value |
|---|---|
| `slug`, `version` | The page and its last version |
| `confirmed` | Whether the reader pressed Confirm in the Answers pane on that version. The pane shows the button only once every question not `decided` is answered, while Waiting for answers is Agents wait in the settings, so `confirmed` is always `false` while the user tells you; publishing a new version takes it away |
| `id`, `number` | The question's `id`, and its number on the page, through the page (Q1 is `1`; a question without an `id` counts, so numbers may skip) |
| `question`, `options` | As the data file writes them, Markdown kept; `options` is the `title` of each card for a question of `cards`, none for a question answered by OK |
| `many` | Whether the reader checks any number of options |
| `recommend` | The option recommended: the item's `recommend` when it is one of the options or the cards' titles, else `""` |
| `decided` | The question's `decided`, left out when it has none |
| `answer` | `null` for no answer yet; else `picked` (the options picked, as written), `text` (what the reader wrote under Another answer, `""` for none: the answer in place of the options or of OK, and beside the options checked with `many`; `"OK"` for a question with no options answered by OK, except in a stale answer, where it stays `""`), `at` (when, UTC) and `version` (the page's version it was given on) |
| `answer.stale` | `true` when the question, its options or `many` have changed since: the answer was to the question as it was, and the pane asks for it again |
| `query` | Left out when the reader did not ask back on the question; else what they asked back in the Answers pane in place of answering it (`answer` is then `null`): `text` (their words), `at` (when, UTC) and `reply` (your reply, kept by `--reply`, `""` until you reply). Answering the question, or asking back again, takes it away with its reply |
| `comments` | What the reader wrote on places of the page, oldest first, `[]` for none: `id` (`c.1`, `c.2`, …; one deleted is not given again on the page, but a page removed with `floe rm` and made again starts at `c.1`), `pointer` (the JSON pointer of the value commented on in the data file), `line` (its line in the data file as last published, `0` when lost; a file changed since may have moved it), `head` (the start of what the reader saw there when commenting), `text`, `at` (UTC), `version` (the version commented on), `reply` (yours, `""` until you reply), `stale` (`true` when the value at `pointer` is not the one commented on: changed, or an item before it taken out and another come to its place) and `lost` (`true` when the last version has the place no more). A publish moves a comment whose value went to one other place. 100 at most |
| `commentable` | `yes` when the page takes comments; `redraw` for a page stored before comments were (publish it again or run `floe rebuild`); `large` for a page of more than 5,000 places; `no` for a link or a page published as HTML |

With `--wait`, it reads the answers again each second until the reader confirms them, then prints them as above; a page with no question but those `decided` is printed at once, and so is one confirmed already on its last version. It waits only while Waiting for answers is Agents wait in the management page's settings, and ends too once a question has a `query`, or the page a comment, with no `reply` (exit code 5); a comment with no reply ends it on a page confirmed, or of no question, too.

With `--reply <id>`, it keeps the words given after the slug, in quotes as one argument (`floe answers <slug> --reply <id> "<words>"`; words that start with `-` go after `--`, as in `floe answers <slug> --reply <id> -- "- the first point"`), as your reply to the `query` of the question `id`, or to the comment `id` (one with a `.`, as `c.1`), which the Answers pane shows under it, then prints the answers. A reply replaces the one before; a question with no `query`, one `decided`, or no comment of the `id` is refused. It takes 2,000 characters at most.

| Flag | What it does | Default |
|---|---|---|
| `--wait` | Wait for the reader to confirm the answers | off |
| `--timeout <duration>` | How long `--wait` waits, as `90s` or `10m`; `0` for no limit. Given without `--wait`, it is a usage error (exit code 2) | `10m` |
| `--reply <id>` | Keep the words after the slug as your reply to what the reader asked back on the question `id`, or to the comment `id`. Without the words, words without it, or with `--wait`, it is a usage error (exit code 2) | none |

| Exit code | When |
|---|---|
| 0 | The answers printed; with `--wait`, once confirmed |
| 1 | A failure: no page of the slug (removed while waiting too), `answers.json` or `settings.json` that cannot be read, or the server not answering for 30 seconds while waiting |
| 2 | A usage error |
| 3 | `--timeout` passed before the answers were confirmed: the answers so far are printed, and stderr says so |
| 4 | Waiting for answers is You tell in the settings, so the user tells you when they answered, when it starts or while it waits: the answers so far are printed, and stderr says to stop and wait for the user |
| 5 | The reader wrote to you on the page and waits for your reply (a `query` or a comment with no `reply`), when it starts or while it waits: the answers so far are printed, and stderr says to reply with `--reply` and wait again |

With `--wait`, a page that has no question to answer, or whose answers are confirmed (`confirmed` is true), is printed at once with 0 when no comment waits for a reply; otherwise `--wait` tells them in this order: 4, then 5, then 0, then 3.

```text
$ floe answers design-notes
{
  "slug": "design-notes",
  "version": 2,
  "confirmed": true,
  "questions": [
    {
      "id": "layout",
      "number": 1,
      "question": "Which layout?",
      "options": [
        "One column",
        "Two columns"
      ],
      "many": false,
      "recommend": "One column",
      "answer": {
        "picked": [
          "One column"
        ],
        "text": "",
        "at": "2026-12-04T15:31:13.840Z",
        "version": 2,
        "stale": false
      }
    }
  ]
}
```

A page named `guide` is read with `floe answers -- guide`, as `floe answers guide` is the command below.

## `floe answers guide`

Print how to ask the user questions on a page and read their answers, [answers.md](agents/answers.md), with the one of its sections The user tells you and Wait for answers that Waiting for answers in the management page's settings chooses. It reads the settings from the store the other commands send to (`FLOE_DIR`) without starting the server. With no store to be had (`HOME`, `USERPROFILE` on Windows, not an absolute path and no `FLOE_DIR`) it prints The user tells you; a `settings.json` that cannot be read, or a `FLOE_DIR` that cannot be used, is refused as `floe theme default` refuses it. `floe guide` points to it. It takes no arguments.

## `floe rm <slug>...`

Delete the pages in order through the server (it is started when it is not running), stopping at the first failure (such as a page that does not exist). A linked file itself is left alone; only its registration is removed.

## `floe archive <slug>...`

Archive the pages in order through the server (it is started when it is not running), stopping at the first failure (such as a page that does not exist). An archived page is left off `floe list` and the management page's list, which shows it under "Archive" on its shelf; it is still served at its URL, downloaded and drawn again by `floe rebuild`. Archiving one again changes nothing. `--undo` gives the pages back to the lists, and so does publishing a page again. This moves the pages alone: a task goes to the archive by its state, `floe task --task X --state archived`.

## `floe tag <slug>... --add <name> --remove <name>`

Put tags on the pages and take tags off them in order through the server (it is started when it is not running), stopping at the first failure (such as a page that does not exist). Give `--add` and `--remove` once for each name, at least one of them. A name is taken as written, trimmed of spaces at its ends, commas and all; one a page has already is kept once, and one it does not have is taken off as nothing. The names given to `--remove` are taken off first, then those given to `--add` are put on, so a name given to both stays on the page, last. Only the names given change: tags written meanwhile from the management page or another `floe tag` stay.

```sh
floe tag design-notes plan --add design --add "cli, api"   # two tags on two pages
floe tag design-notes --remove draft                       # one taken off
```

## `floe task`

Tell a project's open tasks, say which task a page is on, and what a task's state is, through the server (it is started when it is not running). A task is named by its project and its ID; floe does not read what either means. The pages say which task they are on (`task` in each `meta.json`: the task's ID as `name`, the category and the pin), and `tasks.json` in the store holds each task's title, state, outside links and order of categories, and how many times it was changed (`rev`), which a screen sends back so that a task written since is refused. A task a page names always has its row, and a page's category is always among its task's categories: the one write of pages and tasks makes them. A page naming a task of no row, as a hand edit of `tasks.json` leaves, shows the name on its row, and the task is not listed; the next write of the page's task makes the row: `floe task --slug` of the page with a flag, or Set task, a pin, or the way back of Take off the task on the management page.

A page's category is where the task's page places it among the task's pages, under a heading of its own; the user decides it.

```sh
floe task                                                           # the project's open tasks, nothing written
floe task --task "#130" --new --title "Fix login"                  # a new task
floe task --slug design-notes --task "#130"                         # the page on the task
floe task --task "#130" --state doing                               # the task's state
floe task --task "#130" --url https://example.com/issues/482        # a link added to the task
floe task --task "#130" --remove-url https://example.com/issues/482 # and taken off
floe task --slug design-notes --category designs                    # the page's category on its task
floe task --task "#130" --categories proposals --categories designs --categories samples   # the order its categories are shown in
floe task --slug design-notes --pin                                 # pinned, whatever its task
floe task --slug design-notes --task "#131" --parent "#130"         # the page on a child task of #130
floe task --task "#130" --forget                                    # the task's row removed
floe task --slug design-notes                                       # the page told as it is, nothing written
```

Each task and page written is told on a line of its own, as the store left it: a task `made` (it had no row), `changed` (a field changed, or a page came to it or moved to another of its categories) or `unchanged` (a field was given, its value as it was), with the fields given, and its categories when a page's was added to them; then a page with its task, category and pin. A task the write left as it was, with no field given, is not told. A task of no project is `in no project`. A page on no task is told with its project after `no task` (`page design-notes: no task, in project floe`), and a page of no project with `no task` alone. With `--slug` and no other flag, each page is told so as it is and nothing is written, not even the row of a task it names that has none; a slug of no page is refused before any page is told. With `--task` and no field, without `--slug`, the task is told as it is (its state, and its title, URLs, categories and parent when it has them; the URLs and the categories each quoted, `urls "https://…" "https://…"` and `categories "designs" "samples"`, and `no urls` or `no categories` when a write took the last off) and nothing is written; a task of no row is refused.

With no flag but `--project`, the open tasks of a project are told, the states `todo` and `doing`, a line each as `--task` tells a task, and nothing is written. The one changed last comes first (made, a field changed, or a page come to it or moved to another of its categories, an undo on the management page too), and those changed at the same time go by name; done and archived tasks are left out (`floe task --task <ID>` tells one of any state). The project is the working directory's when `--project` is left out, the one `floe publish` puts a data file's page in; `""` is no project. A page published by `--link` is in the project of the linked file, which `floe task --slug` and `floe info` print, and `floe publish` too when the page is new or moved. A project with no open task is told `no open task in project floe`, which is not a refusal. A flag but `--project` with no `--task` and no `--slug` is refused, as it changes a task or pages that are not named.

```text
$ floe task
task #130 in project floe: state doing, title "Fix login"
$ floe task --task "#130" --new --title "Fix login"
task #130 in project floe: made; title "Fix login"
$ floe task --slug design-notes --task "#130"
task #130 in project floe: changed
page design-notes: task #130 in project floe
$ floe task --task "#130" --state doing
task #130 in project floe: changed; state doing
$ floe task --slug design-notes
page design-notes: task #130 in project floe
$ floe task --task "#130"
task #130 in project floe: state doing
$ floe task --slug design-notes --task ""
page design-notes: no task, in project floe
$ floe task --task "#130" --forget
task #130 in project floe: forgotten
```

With `--slug`, the task's project is each page's: `--task` puts the pages on that name in their own projects, and without it each page's own task is changed. `--project` and `--forget` go with a task alone, not with pages, so they go without `--slug`. `--parent` with `--slug` goes with pages of one project. Without `--slug`, `--task` names the task, of `--project` (the working directory's project when left out; `""` for none), and with no `--task`, `--project` names the project whose open tasks are told.

| Flag | Changes | |
| --- | --- | --- |
| `--slug <slug>` | pages | The pages to put on a task, change or tell, by their URL names; give it again for more. `floe task` takes no arguments |
| `--task <ID>` | pages or the task named | With `--slug`, `""` takes the pages off their task and takes their category off, and cannot go with what changes a task (`--state`, `--url`, `--remove-url`, `--title`, `--categories`, `--parent`), nor with a category, which needs a task. A page moved from another task leaves that task and its category, unless `--category` gives it one there, and the page's line says where it was (`; moved from task #1, category "designs"`; taken off, `; off task #1`). A new ID is a task in the state `todo` |
| `--project <project>` | the task named, or the tasks told | Without `--slug` only: the project of the task `--task` names, or, with no `--task`, whose open tasks are told. The working directory's project when left out; `""` is no project |
| `--category <category>` | pages | With `--slug` only, of pages on a task. One not among the task's categories is added at their end, in the same write. `""` takes it off |
| `--state <state>` | the task | `todo`, `doing`, `done` or `archived` |
| `--url <url>` | the task | An outside link, `http` or `https`, added after its others; give it again for more. A task holds 10 at most: one that would bring it over is refused, while a task over 10 by hand still takes the other writes |
| `--remove-url <url>` | the task | A link taken off; give it again for more. One the task does not have is no mistake. A link in both `--url` and `--remove-url` stays on |
| `--parent <task ID>` | the task | With `--slug`, with `--task`: of the one task the pages go on. A task of its project with a row and no parent of its own; a task with children takes none: one level only. `""` takes it off |
| `--title <title>` | the task | `""` takes it off |
| `--categories <name>` | the task | A category of the task; given again for each, the order of its categories, as written; a page's category not in it is added at its end, and one a page has is refused left out. `""` takes them all off |
| `--pin`, `--unpin` | pages | With `--slug` only |
| `--new` | the task | Makes the task named, in the state `todo`, with the fields given; refused for a task there is, and, with `--slug`, for pages of more than one project. A task is made by `--new` alone: any other write of a task of no row is refused, saying there is no such task |
| `--clear` | pages | Off their task, and their pin off; the task stays |
| `--forget` | the task | Without `--slug`. Refused while a page is on it, an archived one too, or it has a child task |

The pages and their tasks are written in one write: everything is checked first (a page that does not exist, a page on no task where the flags change one or give a category, a category with pages left out of `--categories`), so that a refusal writes nothing; then `tasks.json`, and the pages. A page the system cannot write then stops the write there, the tasks and the pages before it written: the same command given again finishes it. A task a page comes to be on gets its row when it has none (`made`), and the page's category is added at the end of its categories. A page whose project changes, by `floe publish --move-project` or the page's Edit on the management page, is taken off its task: a task is of its project, and one of the same name in another is another task.

The task list, at `/tasks` of the server, lists the tasks of one project by state. Opened without one, it takes the project you last had in this browser while it is there, else the one with the task in progress that changed last, else the first on the shelf, and writes it in the URL. The tasks of each state go the latest changed first, each with its pages, how many are unread and its link, under the pages of that project that are pinned, each with a × that takes its pin off. A project with no task, whose last pin is taken off, is then no longer on the list, and its screen says so as for any such project. A task's place on the list is its state alone: `archived` puts it under Archive, whatever its pages are. The switch to it stands beside the logo, with no task too.

**Create task**: "+ Task" in the task list's left column, under the projects (in Filter on a narrow screen), makes a task of the project shown, from a task ID and a title. Made, the list goes to To do with the new row marked. An ID already there is said so, and "Open the task" goes to its page. The screen of no task anywhere has the same button, and asks for a project of those the pages have, or "Not set"; for a project no page has, use `floe task --project`. The archived list and a project not on the list, named in the URL, have no such button.

A task with no page and no child has "Delete the task" on its page: two presses delete it and go back to the list, the way `--forget` does. A task's page has "Edit" over its pages, which opens the task's ID, title, URLs and categories in one dialog. A new ID moves the task's pages, the archived too, and the parent of its child tasks with it, in the same write, and the screen goes to the task's page by the new ID; an ID of another task of the project is refused. The old ID names no task after: a link to its page shows none, and `floe task --slug` with `--task` of the old ID makes a new task of it. Its URLs are added by "Add a URL" under them, which opens a small dialog where one is typed and Add or Enter adds it, taken off by each one's x button, and reordered as the categories are, by a URL's grip, dragged, or by its up and down buttons; the task's page and the list show them in that order. The categories are reordered, added and deleted there, their names kept: moved by a category's grip, dragged, or by its up and down buttons, which a touch screen shows alone; added by "Add a category" under them, which opens a small dialog where a name is typed and Add or Enter adds it; and deleted by a category's x button, which a category with pages, archived ones too, has but cannot press: take its pages off it first, by "Take off its task" or "Set task" in a page's `…`, which an archived page has too. The order is written whole. A category is always among its task's, as a page put on one adds it; one with pages left out of the order is refused, and the dialog says so. Only what was changed is sent, of the URLs those added and those taken off, and their order only when it was changed, those not in it staying after it, so that nothing written meanwhile is undone: one written meanwhile is refused, and the dialog keeps what was changed and reads the rest again; a task deleted meanwhile is not made again. A task's row opens the task's page, at `/tasks?project=…&task=…`: its pages under their categories, in the order `--categories` wrote and then as they first came, those of no category first, under the heading No category while there are any, and within each the archived after the rest, dimmed and marked Archived; a category of no page is headed too; "Add" beside the heading of its pages, "Pages N" (N is how many, the archived left out; "Pages" alone when there are none), finds a page of the project, not archived, to put under the category chosen in its dialog, No category at first, moving one of another category, or, after a dialog asks whether to move it and Yes, one of another task; "Add a category" beside its choices names a new one in a small dialog, created at the end of the task's categories as the page is put, and not at all when the dialog is closed without one; and over them its state to change, its link, and, once it is done, a button that archives the task, as `--state archived` does: its pages stay as they are, archived on their own by their rows or `floe archive`; the same button then gives the task back, to done. A task is written from its page, a dialog or the list as the screen last read it: one written by another session meanwhile is refused, and the screen reads the tasks again. Opening it reads nothing, and a page opened whole from it goes back to it, as one from the pins goes back to the task list. `h`, the `‹` by the title and the bar's Task list go to the project's list at the state the task is in now, with the focus on the task's row.

A page open whole has the bar's Pages and Task list too, the one of the list it was opened from marked as the screen shown (the page list, opened by its URL; the task list, opened from a task's page). Its way back is where it was opened from: opened from the page list or the task list, that link of the bar; opened from a task's page, a back link beside the logo that says the task's ID; and at 56rem or less, where the bar's links do not show, a back link of its mark alone, whichever opened it. `h` goes the same way. Back on the list, by that link, `h` or the browser's own way back, that page's row has the focus and the page is open beside it at the same version, unless it was left unread. The logo always goes to the page list. A page that is not among the rows that opened it (from the search, or another tab) goes back to the page list.

A page's `…` menu does the same by hand: it pins the page or takes the pin off, opens its task, `Set the task` names its task's ID, its category, and a new task's title, and `Take off the task` takes the page off its task, the toast's Undo putting it back on the same task and category; a task's own title, URLs and order of categories are edited on its page, and its parent in its family card there. The names offered say each task's state, and a page put on a task is told so, with a link to it. A page on another task is moved only after a dialog asks, Yes or No (No writes nothing), and the toast names the task it left. An ID of no task is a new task, which needs a title. The page list's rows show a page's task and pin, as a way to them.

**Child tasks**: a parent is set with `--parent`, or on a task's page. A task's page with no family has two parts under its head: "Parent task" and "Child tasks", each with "+ Add". "+ Add" over the parent task takes a task of the project as the parent, or makes a new one with an ID and a title, in the same write; a task with a parent has "Change" there instead, which moves it, saying from which. A button at the right of a parent's or child's row takes the child off its parent at once, shown as the row is pointed at or reached by keyboard (always on a touch screen); the toast says so, with "Undo", and so does a change of parent, while the parent before can be one. "+ Add" over a task's child tasks, on the page of a task with no parent, makes a new task under it, of no page yet, to do, with an ID and a title; a task of that project may be chosen or named instead, which becomes a child with the title it has, out of another parent's too, as the dialog says before it is done; one with children is refused. A parent and a child are separate tasks, each under its own state on the list. A child's row names its parent in words, and a parent's row says how many children it has. A task's page shows its children, or its parent, over its pages in a card, each row headed by its state, the children by state and the one changed last first; pressing one opens that task's page (`j` and `k` do not stop on them). Changing a parent's state changes nothing of its children. Whether a task is archived is its own too: "Archive" touches that task alone, and not its pages, its parent or its child tasks. A `parent` written by hand that breaks these (a task of no row, itself, a task with a parent) is not refused: the task shows as having no parent. Changing a page's project does not move its task's row, so the family stays in the first project.

A page keeps its `task` when published again, renamed or drawn again. `tasks.json` that cannot be read, or holds another state or a URL other than `http` or `https`, is refused and not written over: mend it by hand. So is one holding a key floe does not know, a key twice, or a key of another case (`Title`).

## `floe task guide`

Print how to read the task list, put pages on a task and change a task, [tasks.md](agents/tasks.md), whole: what a task holds, the commands, and what floe refuses. It is the doc itself, for an agent to read before it reads or writes tasks; `floe guide` points to it, whether Put pages on tasks is on or off. It takes no arguments.

## `floe serve`

Run the server in the foreground on `127.0.0.1` until SIGTERM, SIGINT or `floe stop`; it stops once the requests under way are done (10 seconds at most), and, stopped right after it started, once its first read of the templates, parts, themes and icons ends; a second signal ends it at once. When it has the port it prints `serving <store> at http://127.0.0.1:7325/` on stdout (the store is `FLOE_DIR`'s, the port `FLOE_PORT`'s), and nothing else. The commands [The server](#the-server) lists start the same server in the background, so this is mainly for seeing why a server does not start: what happens to one that runs is in its `server.log` ([The server](#the-server)). A background server that does not start is told as `the server did not start; run "floe serve" to see the error`. Closing the terminal of one in the foreground (SIGHUP) ends it at once, as a second signal does, and neither writes that it stopped.

## `floe stop`

Stop the background server, and return once it is gone, so that a command right after starts its own. Without one, it prints `server is not running` and exits 0.

---

## `floe diagram render <spec.yaml>...`

Check each diagram spec and print the diagrams, in order, as one HTML fragment of inline SVG on stdout, to paste into an HTML page of your own: a whole document with `<!doctype html>`, `<meta charset="utf-8">` and `<html lang>`, since `floe publish --link` shows the file as it is. With `--page`, it prints them as such a page of their own, to open or link as it is. In a data file, write the spec in a `diagram` part instead ([diagrams.md](agents/diagrams.md), which tells how a spec is written). A relative path is resolved against the working directory.

- A spec is checked against the diagram's schema, then laid out once for every language its text is written in, and checked: text that overflows, parts that overlap or stick out of the canvas, edges through boxes, crossings … ([diagrams.md](agents/diagrams.md) lists the checks).
- Every mistake of every spec is printed as `file:line:column: message` (`file: message` for one of the whole spec), in the order the specs were given, and nothing is drawn until all are fixed (exit code 1).
- The text is written in the language of `--lang` (`en` when left out). A language a text does not have falls back to English.
- The fragment starts with the assets: `default`'s palette on the diagrams alone, the diagrams' style, which takes its colours from the palette's CSS variables, and the script that zooms them. The page around the diagrams keeps its own colours and variables, and the diagrams take none of the page's: the palette and `color-scheme: light` are set on the diagrams' roots, so a variable or a color-scheme on the page's `:root`, or on an element holding them (a dark panel), does not reach them. Each diagram paints its own ground, the palette's `--bg` (`default`'s, `#f4f3f0`): on a dark page it stands as a light box, unless you set `--bg` on its roots as below. To draw the diagrams in the page's colours, set the palette's variables on their roots, outside any cascade layer (`.floe-zoom-tools, .floe-zoom { --accent: …; }`): the fragment's palette is in the layer `floe.palette`, which comes after the layers the page names first, so a rule in one of the page's layers (Tailwind's `@layer components`) loses to it, and a rule outside layers wins. Keep the assets in the same tree as the diagrams (the document, or one shadow root). In a shadow root the diagrams take their colours, but not the toolbar or the zoom: the script looks for diagrams in the document only. Read the page in a browser that `floe publish` above names: one that does not read `@scope` draws the diagrams without colours. The CSS that `floe part show diagram part.css` prints takes the palette's variables and has none of its own, so a page without a palette takes the fragment's assets, not that CSS. Readers zoom a diagram drawn smaller than its actual size with the buttons, Ctrl / ⌘ + wheel or a pinch, and drag or use the arrow keys to move while zoomed. A page needs the assets once; holding them more than once does no harm.
- Drawing is held to 512 MiB of memory and 30 seconds a file as `floe check`'s is: past either, floe stops and says so at the file it was drawing (exit code 1).

| Flag | Description |
|---|---|
| `--lang <tag>` | The language to write the diagrams' text in (`en`, `ja`). Defaults to `en`. |
| `--no-assets` | Print the diagrams without the assets, for a page that already holds them. |
| `--page` | Print the diagrams as a whole page, with `<!doctype html>`, `<meta charset="utf-8">`, a viewport and `<html lang>` of `--lang`, the assets in its head, to open as it is. Not with `--no-assets`. |

## `floe diagram inspect <spec.yaml|data.yaml>...`

Check each diagram as `floe diagram render` does, and print where each part went. It lets one check that edges meet the rows they mean and labels sit in their areas, without seeing the drawing.

```text
api.yaml: diagram "The API" 392x140
graph 20,20 176x100
box "a" 20,20 80x29
box "b" 20,91 72x29
box "c" 116,91 80x29
box "note" 300,20 72x29
edge "a"→"b" M46.67,49 V91
edge "a"→"c" M73.33,49 V67 H156 V91
the label "HTTPS" of edge "a"→"b" 23.67,61 46x18
```

- A file with a key `template` at its top is a data file: its diagrams, in `details`, `tabs`, `columns` and the `parts` of an item of `entries`, `checks` or `options` or of a step of `runbook` too, are read after the template's schema, in the order they are written. Any other file is a spec. A mistake off the diagrams that the schema refuses stops the file, as nothing can be said of what is under it.
- Each diagram prints a line of where it is written (`file:line:column:`, or `file:` for a spec), its title and its canvas. Then, a line for each `graph` and `tree`, in the order they are written: the area all it lays out takes, by its top left and size (`graph 20,20 176x100` reaches x 196 and y 120). Then, a line each: a part's area, a frame's heading, an edge's path and the ends it joins, a label's area and the circles it is in.
- Where is printed on stdout and mistakes on stderr, and the exit code is 1 when there is one. A diagram the checks refuse is printed too, as a guide: fixing it may move its parts and edges, and a `graph` with a mistake has only what it got as far as, and its area line covers only that; or it has nothing, and no area line. A diagram that gets no layout (a mistake of its YAML or schema, an `example` there is none of) prints no line.
- The checks of a data file's template and parts do not run, and the rest of its page is not checked (its items of format `html`, its images, what its parts' functions refuse): `floe check` checks the whole page. A diagram that a part of one's own draws with `{{diagram}}` is not among them. A data file lacking `template` is read as a spec, and told so in the words for a spec; a spec with one is read as a page.
- Drawing is held to 512 MiB of memory and 30 seconds a file as `floe check`'s is: past either, floe stops and says so at the file it was drawing (exit code 1).

## `floe diagram example [kind]`

Without a kind, list the built-in examples, one per kind of diagram (architecture, AWS architecture, AWS architecture laid out by floe, class, ER, flow, Gantt chart, Git branches, mind map, organisation chart, quadrant, sequence, state, swimlane, timeline, Venn): each line holds the kind, where it is (`floe`), its shape, `-`, as an example is copied rather than written as a value, and a summary, tab-separated, as `floe part list` prints them. With a kind, print its spec; its comments explain the grid it was laid out on. Every example passes the checks. Its text is written in English and Japanese (`{en: …, ja: …}`), as a spec may write it. The AWS examples draw AWS icons, so render them after `floe icons fetch aws`.

## `floe diagram guide`

Print how to write a diagram, [diagrams.md](agents/diagrams.md), whole: the two ways to write one (by hand, or as a `graph`), how to write each so that floe does not refuse it, and every part and key. It is the doc itself, for an agent to read before it writes a diagram. It takes no arguments.

---

## `floe icons fetch <set> [zip-or-url...]`

Keep an icon set in `FLOE_ICONS_DIR/<set>` for the `icon` parts of diagrams. floe ships only `lucide` (*`floe icons search`*), which is never fetched: `floe icons fetch lucide` is refused. The clouds' icons and Simple Icons' logos it does not ship; each machine fetches a set once. The sets:

| Set | Icons |
|---|---|
| `aws` | The [AWS Architecture Icons](https://aws.amazon.com/architecture/icons/): the 48px service and resource icons and the 32px group icons. The Icon package zip is about 14MB. |
| `gcp` | The [Google Cloud product icons](https://cloud.google.com/icons): the core products' own icons (`gcp/cloud-run`) and the product category icons (`gcp/category/networking`), which Google's guide has every other product take. Two zips, about 1MB in all. The legacy icons, which Google has deprecated, are not fetched. |
| `azure` | The [Azure architecture icons](https://learn.microsoft.com/azure/architecture/icons/) (`azure/virtual-machine`). Their page lets the zip be downloaded only after agreeing to their terms (use in architecture diagrams, training materials and documentation; do not change their shape; do not use them for your own product or service), so floe does not download it: agree, download the zip, and pass it or its URL. About 1MB. |
| `simple-icons` | [Simple Icons](https://simpleicons.org): logos of companies and products (`simple-icons/github`, `simple-icons/docker`, `simple-icons/kubernetes`), each a shape of one colour, drawn in its brand's colour, which the release's data (`data/simple-icons.json`) gives and the fetch keeps, or in the `tone` of the `icon` part: give a logo close to the ground's colour a `tone`. The zip of the newest release, which the [page of its tags](https://github.com/simple-icons/simple-icons/tags) links, about 3MB. A new release comes about every week and may drop or rename a logo, which a diagram then refuses (`diagram_icon_unknown`): to hold one release, pass its zip's URL, which holds its version (`floe icons fetch simple-icons https://github.com/simple-icons/simple-icons/archive/refs/tags/16.39.0.zip`). A release before 15.0.0 holds no colours, and its zip is refused. The set is CC0, but some logos carry a licence of their own, and each logo is its owner's trademark: use it as the brand's guidelines say. |

- Without a zip, the set's packages are found on its official page and downloaded (not for `azure`). Zips downloaded in a browser, or their URLs, can be given instead, one for each package of the set: `gcp` takes both of its zips, in either order. A relative path is resolved against the working directory.
- The version of `gcp` and `azure`, whose packages hold none, is a hash of their icons.
- A version already there is kept. `--force` fetches it again.
- The icons are replaced as a whole: if that fails, the previous ones stay.

| Flag | Description |
|---|---|
| `--force` | Fetch the icons again even if that version is already there. |

## `floe icons search <set> <word>...`

List the icons of the set (`lucide`, `aws`, `gcp`, `azure`, `simple-icons`) whose name contains every word (case does not matter), one per line: the name to give an `icon` part (`lucide/…`, `aws/…`, `gcp/…`, `azure/…`, `simple-icons/…`) and its category, tab-separated (`simple-icons` has no categories: its lines end in the tab). `lucide` is built into floe: the 2,052 icons of [Lucide](https://lucide.dev) 1.72.0 (ISC), such as `lucide/users`, `lucide/database` and `lucide/server`, each in the category Lucide gives it, searched with no fetch and no `FLOE_ICONS_DIR`. Its lines, and the logos of `simple-icons`, draw in the diagram's text colour, or in the `tone` of the `icon` part. A common short name of a service (`alb`, `s3`, `gke`, `aks`, `vnet`), or of a thing (`db`, `person`, `browser` in `lucide`), finds the service first, then its resources (`s3 bucket`), and an icon whose name, but for its folder, is the word comes first too (`user` lists `lucide/user` before `lucide/book-user`, and `server` lists `aws/res/server` first); floe keeps a short list of these, and any other word is matched only against the names. A short name finds the services of the set named alone (`k8s` is EKS in `aws`, GKE in `gcp`, AKS in `azure`). The set is needed (`floe icons search gcp storage`), so that a diagram of one cloud does not take another's icon; a set not fetched is told with how to fetch it. A word with spaces is searched as its words (`"api gateway"` as `api gateway`). When `gcp` finds nothing, the message also says that a product without an icon of its own is drawn with its category's icon and its name as the label (Google's guide; `floe icons search gcp category` lists them).

---

## The server

- `floe publish`, `floe rebuild`, `floe list`, `floe rm`, `floe archive`, `floe tag` and `floe task` start the server when it is not running, and keep using it otherwise.
- They ask the server to check, save, draw, list and delete pages: the server is the only one that writes the store. A publish sends the data file (and the images the server asks for), and the server checks and draws it with its own templates, parts, themes and icons.
- After floe is reinstalled (another version, or a rebuilt binary), the next of them stops the running server and starts its own, and says so on stderr: `stopping the server on port 7325 (pid 1234), which was of another build of floe, to start this build's`. It says so too when no server then starts, or the server does not stop; when several of them ask together, the one whose request the server took says it.
- The one that starts the server says so on stderr, with the directories it draws with: `started the server on port 7325, which draws with the templates of "…", the parts of "…", the themes of "…" and the icons of "…"`. One that finds the server running, or whose server does not start, does not say it; one that replaces a server of another build says both lines.
- The server keeps running until `floe stop`, a command of another build replacing it, logout or reboot.
- The server writes what happens to it in `server.log` in the store (`FLOE_DIR`): that it starts, that it stops and why (`floe stop` or a command of another build, or SIGTERM or SIGINT), that it stopped, a request that panicked with its stack, and what the runtime wrote when it crashed (those lines have no time or pid). A line is `key=value`s after its `time=` and the `pid=`; the stack is one `stack=` value, its line breaks written `\n`. A request that panics is answered with a 500 that says where the stack is, and the server goes on. At the next start, a `server.log` over 1 MiB is moved to `server.log.1`, replacing the one before. A server ended by SIGKILL, SIGHUP, a second signal or a power cut writes no end: its last line is the one that says it serves. A server still stopping (10 seconds at most for the requests under way, then, stopped right after it started, until its first read ends) when the next one starts and moves the log aside writes its last lines to `server.log.1`. A `server.log` that is not a regular file (a FIFO, a directory) keeps `floe serve` from starting.
- The server draws with the `FLOE_TEMPLATES_DIR`, `FLOE_PARTS_DIR`, `FLOE_THEMES_DIR` and `FLOE_ICONS_DIR` of the command that started it: set them in the shell's environment, where every command takes them, rather than on one command. Those of a repository's documents are not for the server: keep them out of the shell ([repository.md](repository.md)).
- A `floe publish` or `floe rebuild` with other ones is refused until `floe stop`. `floe list`, `floe rm`, `floe archive`, `floe tag` and `floe task` do not draw and take any, but the one that replaces the server after floe is reinstalled is refused with other ones too, as the new server would draw with them.
- A server serves one store (`FLOE_DIR`) on its port: while it runs, a command for another store is refused, naming the store it serves (the paths in such a refusal are in Go's double quotes, not a shell's). To send the command to that server, set `FLOE_DIR` to that store; the lines above then apply to it (`FLOE_TEMPLATES_DIR` and the others, and a server of another build being replaced). To keep your own store, give it another `FLOE_PORT` (in the shell's environment, where every command takes it), or run `floe stop` and the command again. When the store the server names is not an absolute path on this system (a server of another system that the port reaches, such as floe in WSL seen from Windows), the refusal says only to give your store another `FLOE_PORT`.
- It listens on `127.0.0.1` only. It refuses other host names (against DNS rebinding) and writes from other sites.
- A stored page is served as it was drawn; its CSP and sandbox are sent with it. Pages run in the sandbox, so their scripts cannot reach the management page's API. The frame takes from a page only that it was read and the keys that move on or open a modal.
- A publish whose data file or images changed makes a new version of the stored page; publishing the same content, `floe rebuild` and changes on the management page make none. A page keeps its last 20 versions, the oldest going first.
- The store keeps which version of each stored page was read in `reads.json`, by the page's `id` in its `meta.json`, which stays when the page is renamed or published again; links and folders have no such record. A page removed, or replaced by another file's, has its record removed first: when `reads.json` cannot be read or written, the removal or the publish is refused and nothing is changed. A stored page from before floe first wrote it counts as read. When `floe serve` cannot read it, it goes to `reads.json.broken` and a new one takes its place, every page then counting as read; mend it by hand to keep what it held. "Mark as unread", in the toast as a page you open becomes read and in a page's menus, takes it back to how it looked before you opened it, until you open it again. An archived page is never unread: its row has no dot, bold title or new version mark, nothing counts it, and neither the toast nor its menus offer to mark it unread.
- The scripts of a page drawn from a data file cannot send what it holds out with `fetch`, XHR, images from elsewhere or forms, its download included. Linked HTML loads what it loads.
- A page opens at the part its URL names (`/a/<slug>/#part`), and a move to a part inside it is kept in the URL, so that a copy of the URL or a reload opens that part.
- The management page downloads a page as one file: the stored page, or a linked file, with its CSP in a `<meta>`. A stored page drawn from a data file names on its parts, and on the fields its template draws itself, where each value is in the data file (`data-floe-at`); write a page for a repository with `floe render`, which names none.
- The management page's settings (the gear at the end of the list's bar, on a window wider than 40rem; a page shown whole has none) open on their list, each item with its value under a heading: Theme for new pages under Theme, Waiting for answers under Pages, and Put pages on tasks under Tasks. A part is opened from its row, and the settings link over its heading goes back to the list. Theme for new pages chooses the default theme, from a card of a sample page drawn in each theme, floe's and your own. A page that names no theme takes it when it is first stored; the pages stored already do not change, even when stored again, which a note over the cards says too (a page's own theme is changed from its menu's Theme). Waiting for answers chooses how an agent learns that the user answered a page's questions: with Agents wait, `floe answers guide` prints its Wait for answers section, and an agent waits for the user to confirm in the Answers pane; with You tell, the user answers in the Answers pane, which gives the words to tell the agent in its terminal; an agent reads this change when it reads the guide again. Put pages on tasks is turned on or off: on, `floe guide` prints its Tasks section's Ask after publishing, which has an agent ask which task to put each new page on and under which of its categories; an agent reads the change when it reads the guide again. The store keeps all three in `settings.json`, and saving one keeps the others; a `settings.json` that cannot be read refuses a new page drawn from a data file until one is saved again, which writes it anew.
- A page's menu (…) has Edit, which changes its title and description, and its slug and project under Slug and project, which is folded: the project's name is typed in its Project.
- A page's menu (…) has Theme, for a page drawn from a data file, stored or linked: the theme picked there becomes the page's theme and draws its last version again, the versions before staying as they were drawn. It stays, rebuilt too, until a publish names another theme with `--theme` or `theme:`, and a page that replaces another file's (`--force`) is new. A linked data file is drawn in the theme its file's `theme:` names once that is not the one it named when linked or last picked. A theme the page cannot be drawn in leaves it as it was.
- A stored page of two versions or more shows what changed between any two of them on the later version's page itself, in its theme and parts: words added are underlined in green, words gone struck through in red where they were, and what is gone of a list, a section or a part goes back in its shape by the part it was in (before it when it came before all that is left of it, else after), struck through; a table's rows and cells gone stay in their place in it, an ol's items with their numbers. A diagram or image that changed is framed, and its earlier version opens under it. A block is framed only where its words cannot show what changed. The contents list the sections that changed; `n` and `p` go from one change to the next. It opens from `Diff` over the page, and a page newly at another version says what changed since the one read. Opening it reads nothing; closing it opens the page, which reads it. A link and a folder have no versions. Bold, a link's target and CSS do not show; an image in a line of text is compared by its alt. A diff whose later version is the last is drawn in the page's theme; one between two versions before it, and a version before the last opened, show the theme that version was drawn in.
- Printed from its frame, a page comes out one screen long, with a note to open it alone and print it there.
- The management page has one help, the same on every screen, with the version of floe at its top: what floe is and what the management page does, the page list, the task list and a page opened, the shortcuts of every screen, what templates, parts and themes are with the ones this server draws with (built-in and your own apart, as `floe template list`, `floe part list` and `floe theme list` list them), and how your agent makes your own. The `?` button in the list's bar, before the settings, opens it on what floe is, on a window wider than 40rem (a page shown whole has none); the key `?` opens it on the shortcuts, the group of the screen you are on first. At 40rem or less its contents are a choice at its top. The management page takes keys: `Ctrl+K` (`⌘K`) searches the pages. In the list: `j` `k` or `↑` `↓` move over the rows, `Enter` opens a row whole, `x` selects (as does Select in a row's menu), `f` stars, `/` goes to the search; pressing a row whose page is open beside the list, as a double press does, opens it whole; `d` opens what changed in the page open. On a page open whole: `j` `k` go on through the rows that opened it, `h` goes its way back, `f` stars, `d` opens what changed since the version read, whose `n` `p` go to the next and previous change and `d` closes, `/` searches the pages. After a press inside a page, `j` `k` `h` `d` `?` `/` `Ctrl+K` still work on a page floe drew, and `Ctrl+K` alone on a linked HTML file, which may use the letters itself.

## Environment variables

| Variable | Description |
|---|---|
| `FLOE_DIR` | Where pages are stored. Defaults to `$XDG_DATA_HOME/floe`, else `~/.local/share/floe`. |
| `FLOE_PORT` | The port (default `7325`). A decimal number from 1 to 65535. |
| `FLOE_ICONS_DIR` | Where `floe icons fetch` keeps icon sets, a directory each (`aws`, `gcp`, `azure`, `simple-icons`); the built-in `lucide` needs none. Defaults to `$XDG_DATA_HOME/floe-icons`, else `~/.local/share/floe-icons`. |
| `FLOE_TEMPLATES_DIR` | Where templates of your own are, a directory each ([templates.md](agents/templates.md)). Defaults to `$XDG_CONFIG_HOME/floe/templates`, else `~/.config/floe/templates`. |
| `FLOE_PARTS_DIR` | Where parts, looks and shared schemas of your own are ([parts.md](agents/parts.md)). Defaults to `$XDG_CONFIG_HOME/floe/parts`, else `~/.config/floe/parts`. |
| `FLOE_THEMES_DIR` | Where themes of your own are, a directory each ([themes.md](agents/themes.md)). Defaults to `$XDG_CONFIG_HOME/floe/themes`, else `~/.config/floe/themes`. |
| `BROWSER` | The command that opens a new page. Defaults to `open` on macOS, the default browser on Windows, else `wslview` or `xdg-open`. |

Each `FLOE_*` directory is an absolute path. floe reads one place wherever it runs, so a relative one is refused, and so is one starting with `~`, which no shell read (`FLOE_PARTS_DIR is ~/x, a relative path; set it to an absolute path`). A relative `XDG_DATA_HOME` or `XDG_CONFIG_HOME` is ignored, as the XDG spec says.

A command is told of the settings it uses alone, when it uses them. A directory set that cannot be used, as it is not a directory or cannot be read or written (or, for your own templates, parts and themes, is not there), is refused by its variable's name:

```text
floe: FLOE_PARTS_DIR is /tmp/t/missing, which cannot be used as a directory (no such file or directory); make it a directory floe can use, or set FLOE_PARTS_DIR to another directory
```

- `FLOE_TEMPLATES_DIR`, `FLOE_PARTS_DIR` and `FLOE_THEMES_DIR` are used by every command that draws a page or reads your own (`floe check`, `floe render`, the `template` and `part` commands, and the server, which draws), so one set that is not there stops them. Their default that is not there is none: floe draws with its own alone. A default that is there but is no directory is refused.
- `FLOE_DIR` is used by the server, and so by the commands [The server](#the-server) lists, and made when it is not there. `FLOE_ICONS_DIR` is used by the icons commands, which make it, and by the diagrams that show an icon, at the diagram.
- Without `HOME` (`USERPROFILE` on Windows; or with one that is not an absolute path), a directory that has no other default is none: `floe check` runs with floe's templates, parts and themes alone, while a command that writes there (`floe template new`, `floe list` for `FLOE_DIR` …) asks for the variable to be set.
- Keep `FLOE_PARTS_DIR`, `FLOE_THEMES_DIR` and `FLOE_TEMPLATES_DIR` apart: two that are one directory, or one in the other (through a symlink too, and a symlink to a directory not there yet where it leads), are refused for their names before anything in them is read, a setting not there yet too. A command compares only the ones it reads, and a default only when it is there; `floe part new`, `floe theme new` and `floe template new` refuse to make what would be in, or hold, the directory of another kind.

```text
floe: FLOE_PARTS_DIR (/tmp/pp) and FLOE_THEMES_DIR (/tmp/pp) are one directory, or one is in the other, where floe would read the files of one as those of the other; make FLOE_PARTS_DIR and FLOE_THEMES_DIR two directories, neither in the other
```

## Windows

floe runs on Windows 11 (amd64 and arm64; arm64 is built but not tried), on NTFS. Windows 10 is not supported: it takes a name such as `NUL.png` for a device, which Windows 11 takes for a file. ReFS and FAT are not tried. Files in a OneDrive folder are read and linked as elsewhere; one kept online only is read too: OneDrive downloads it when floe reads it.

- Install: `irm https://raw.githubusercontent.com/sukekyo26/floe/main/install.ps1 | iex` in PowerShell (Windows PowerShell 5.1 or PowerShell 7) puts `floe.exe` in `%USERPROFILE%\.local\bin`. `FLOE_VERSION`, `FLOE_INSTALL_DIR` and `FLOE_INSTALL_TIMEOUT` are as for `install.sh`; `FLOE_ADD_TO_PATH=1` adds the folder to your user `Path`, which is left alone otherwise. A download that stops midway is given up on after `FLOE_INSTALL_TIMEOUT` seconds by PowerShell 7.4 and later; after 5 minutes by Windows PowerShell 5.1, whatever the setting; and never by PowerShell 7.0 to 7.3, which also do not say that the time ran out. A server that keeps sending, however little, before the limit each time is waited for.
- `floe.exe` is not signed. Check where it came from with `gh attestation verify floe.exe --repo sukekyo26/floe`.
- Places: as on Linux, under your home, which is `%USERPROFILE%` (`HOME` is not read): pages in `%USERPROFILE%\.local\share\floe`, icon sets in `%USERPROFILE%\.local\share\floe-icons`, your own templates, parts and themes in `%USERPROFILE%\.config\floe\templates`, `…\parts` and `…\themes`. `XDG_DATA_HOME`, `XDG_CONFIG_HOME` and the `FLOE_*` settings are read as on Linux, each an absolute path with its drive (`C:\floe\pages`). floe does not expand `~`, nor does PowerShell in quotes: `$env:FLOE_DIR = '~\x'` is refused (`FLOE_DIR is ~\x, a relative path; set it to an absolute path`); write `"$env:USERPROFILE\x"`.
- floe writes no permissions: the default places are as private as your profile, but a `FLOE_*` directory elsewhere (`C:\floe`) may be read and changed by other users of the PC.
- floe opens only what is on a local drive under an ordinary name. A network share (`\\server\share`, `\\wsl.localhost\…`), a network drive (`Z:` mapped to a share), a volume mounted in a folder without a drive letter, a device, a pipe, a stream's name (`a.yaml:x`), and a link to one, are refused, whether a data file, a repository, the store or a directory of your own. A file floe reads there, and a place it writes to (the store, `floe render`'s output, `floe skill install`, `floe part new` and the like, `floe icons fetch`), is refused with `this is not on a local drive under an ordinary name: …`. A directory a `FLOE_*` setting names is refused as that setting's (`FLOE_DIR is Z:\x, which cannot be used as a directory (not on a local drive under an ordinary name: Z:); …`), but for the icons' directory when floe reads icons from it, which is refused as a file it reads. A path given or linked relative to a drive's working directory (`C:x`) is refused too: write the whole path. Where your profile is on a network, set the `FLOE_*` settings to a local drive. Keep `floe.exe` on a local drive too: from a network drive the commands that use the server cannot run.
- Linking refuses, besides what it refuses everywhere, the root of a drive (`C:\`), a directory right under your home with the hidden attribute (one whose name starts with `.` is refused everywhere), and the folders of application data (`AppData`) with all under them, `%TEMP%` too: write a file you link in a project's folder.
- An image path in a data file has no `\`, no `:` and no device's name (`NUL`, `CON`).
- While another program holds a file in it open, a directory cannot be renamed: changing a page's slug or `floe icons fetch` may fail with `Access is denied`; close it and try again.
- Where a file stands in the way of a setting or a default place, as the place itself or as a folder on its path, a command that only reads may take the place for one not there and go on without it; an icons command says the set is not fetched.
- A new page opens in the default browser, unless `BROWSER` names a command.
- floe in WSL listening on `127.0.0.1:7325` may be reached from Windows too, for example through a program that forwards the port (VS Code does, for a window on WSL); stopping that server may then leave the port held by that program. If you run floe on both, set `FLOE_PORT` to another port on one of them (`7326`).
- Run the tests with `TMP` and `TEMP` out of `AppData` (`C:\floe-tmp`), as CI does: what is under `%TEMP%` cannot be linked.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Failure, and a value floe refuses (a refused publish, a missing page, a port in use, a data file or diagram spec with mistakes, an unknown example …) |
| `2` | A command line floe cannot read, or that lacks what it needs (an unknown flag or command, missing arguments) |
