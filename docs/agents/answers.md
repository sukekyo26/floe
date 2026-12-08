# Answers

The user answers a page's questions in the Answers pane beside the page in the management page, and `floe answers <slug>` prints the answers as JSON. The management page's settings choose whether the user tells you they answered or you wait for them to confirm; this doc holds the section of the one chosen.

## Ask

- Give each item of `asks` the user is to answer an `id` (`id: layout`): an item without one is shown, not answered. An `id` MUST NOT be on two questions of a page (`the id "layout" is on another question of this page already`).
- Do not change the `id` of a question once it is answered (the answer is kept by its `id`, and the question is asked again; the old `id` brings the answer back).

## Read the answers

- Do not run `floe answers <slug>` to see whether the user answered (when the user tells you, the pane shows them each run as your read, and asks them to tell you of an answer changed after it): the section of the setting says when to read.
- `picked` holds the options as you wrote them and `text` what the user wrote under Other: with `many`, act on both; else `text`, when there, is the whole answer.
- Do not act on an answer with `stale: true` (it answers the question before you changed it, and the pane asks it again).
- A question with `query` was asked back by the user in the Answers pane, in place of an answer: reply with `floe answers <slug> --reply <id> "<words>"`, which the pane shows under it; do not answer it in the conversation. A `query` whose `reply` is not `""` you replied to already. Words that start with `-` go after `--` (`floe answers <slug> --reply <id> -- "- the first point"`).
- Asked back again on the same question, the new `query` replaces the one before and its reply, and shows with `reply` `""`: reply to it.
- Where a `query` shows the question is to change, change it with its `id` kept and publish the page again: its `query` and reply stay under it (another `id` takes them off the pane).
- Where `text` leaves what to do unclear, make the question clearer and publish the page again: the pane asks it again (the answer goes stale), and the user can ask back there.

## Act on the answers

- Write `decided` on each question settled and publish the page again (the pane then does not ask it).
- When the user says they changed the answers (the pane gives them the words `I changed my answers on the floe page <slug>; read them again`), run `floe answers <slug>` again.

## Comments

- The user may comment on any part or text of a stored page drawn from a data file (`commentable` `yes`); `comments` lists them, oldest first. `pointer` is the JSON pointer of the value commented on in the data file, `line` its line in the data file as last published (a file changed since may have moved it), and `head` the start of what the user saw there.
- Reply to each with `floe answers <slug> --reply <id> "<words>"` (`c.1`), after changing the data file and publishing the page again, saying what you changed or why not; do not answer it in the conversation. A comment whose `reply` is not `""` you replied to already.
- `stale: true`: the value at `pointer` is not the one commented on: it was changed, or an item before it was taken out and another came to its place. `head` is what the user saw; read the value at `line` before acting. A comment on a value you changed as asked turns `stale` once you publish, and stays so after your reply: that is right, and needs nothing more. `lost: true`: the last version has the place no more; reply saying where its value went, or that it is gone.
- `commentable` `redraw`: the page was stored before comments; publish it again (or `floe rebuild`) for the user to comment on it. `large`: it has too many places to take comments. `no`: a linked page or a page published as HTML, which takes no comments.

## The user tells you

- After publishing, ask the user to answer the questions in the Answers pane and to tell you when they have.
- When the user says they answered, run `floe answers <slug>`. A question with `answer` `null` and neither `query` nor `decided` is not answered: decide nothing of it, and tell the user its number and question.
- When the user says they asked back (the pane gives them the words `I asked back on the floe page <slug>; reply to me there`), run `floe answers <slug>` and reply as *Read the answers* says.
- When the user says they commented (the pane gives them the words `I commented on the floe page <slug>; reply to me there`), run `floe answers <slug>` and reply as *Comments* says.

## Wait for answers

- After publishing, ask the user to answer every question in the Answers pane and press Confirm; one they cannot answer yet, they ask back on.
- Then run `floe answers <slug> --wait` in the background. It ends when the user confirms, printing the answers as `floe answers` does.
- A tool that cannot run it in the background ends it at its own limit with nothing printed: give `--timeout` shorter than that limit, and run it again when it ends with exit code 3.
- Exit code 5: the user asked back, or commented with no reply yet (on a page of no question too). Reply as *Read the answers* and *Comments* say, then wait again.
- Exit code 4: the user has you no longer wait. Stop, and read the answers when the user says they answered.
- On a page with no question left to answer, or confirmed already, `--wait` prints the answers and ends at once, without waiting for comments: the user tells you of one written later (`I commented on the floe page <slug>; reply to me there`); then run `floe answers <slug>`.
- Do not wait again on a page you have not changed since the user confirmed (publishing the same content makes no new version, and a wait on the confirmed version ends at once).
- A changed answer takes the confirming away: the user confirms it again before telling you.
