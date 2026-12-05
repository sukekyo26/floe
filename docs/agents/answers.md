# Answers

The user answers a page's questions in the Answers pane beside the page in the management page, and `floe answers <slug>` prints the answers as JSON. The management page's settings choose whether the user tells you they answered or you wait for them to confirm; this doc holds the section of the one chosen.

## Ask

- Give each item of `asks` the user is to answer an `id` (`id: layout`): an item without one is shown, not answered. An `id` MUST NOT be on two questions of a page (`the id "layout" is on another question of this page already`).
- Do not change the `id` of a question once it is answered (the answer is kept by its `id`, and the question is asked again; the old `id` brings the answer back).

## Read the answers

- Do not run `floe answers <slug>` to see whether the user answered (when the user tells you, the pane shows them each run as your read, and asks them to tell you of an answer changed after it): the section of the setting says when to read.
- `picked` holds the options as you wrote them and `text` what the user wrote under Other: with `many`, act on both; else `text`, when there, is the whole answer.
- Do not act on an answer with `stale: true` (it answers the question before you changed it, and the pane asks it again).
- Ask the user where `text` leaves what to do unclear.

## Act on the answers

- Write `decided` on each question settled (the pane does not ask it).
- When the user says they changed the answers (the pane gives them the words `I changed my answers on the floe page <slug>; read them again`), run `floe answers <slug>` again.

## The user tells you

- After publishing, ask the user to answer the questions in the Answers pane and to tell you when they have.
- When the user says they answered, run `floe answers <slug>`.

## Wait for answers

- After publishing, ask the user to answer every question in the Answers pane and press Confirm; one they cannot answer yet, they answer under Other.
- Then run `floe answers <slug> --wait` in the background. It ends when the user confirms, printing the answers as `floe answers` does.
- A tool that cannot run it in the background ends it at its own limit with nothing printed: give `--timeout` shorter than that limit, and run it again when it ends with exit code 3.
- Exit code 4: the user has you no longer wait. Stop, and read the answers when the user says they answered.
- Do not wait again on a page you have not changed since the user confirmed (publishing the same content makes no new version, and a wait on the confirmed version ends at once): write `decided` on the questions settled and publish the page before you wait again.
- A changed answer takes the confirming away: the user confirms it again before telling you.
