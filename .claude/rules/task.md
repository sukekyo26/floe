---
paths:
  - "internal/store/**"
  - "internal/server/**"
  - "internal/cli/**"
  - "internal/ui/**"
---

# タスク

- **タスクは tasks.json、ページの居場所は meta.json の `task`**：書くのは store の lock の中だけで、一覧の置き場所は状態だけで決め、ページの印から計算しない。名指すタスクとカテゴリには必ず記録があり、記録の無いものを推して扱わず（読むときは断らない）、タスクとページのアーカイブは別々
- **タスクの URL は `URLsEdit` の `add`・`remove`・`order` で書く**：足す・外すは変えた URL だけを送り、画面は順を変えたときだけ `order` を送る
- **ページの `task` とタスクは `Store.ChangeTasks`（`PATCH /api/tasks`）1 つで書く**（ページの編集 `PATCH /api/pages` は `task` を持たない）：同じ lock の中で全部を確かめてから tasks.json、meta.json の順に書き、`at`・`rev` を進めるのは `applyChange` だけ。ページのプロジェクトが変わる書き込み（`Store.Edit`・publish の `commit`）は、同じ lock の中でページをタスクから外す
- **プロジェクトの比べは `store.ProjectKey`**：CLI と画面は API の答えの `taskProject` を使い、自分で写さない
- **親子は 1 段だけ**：確かめるのは `Store.ChangeTasks` で、読むときは断らない。新しい親は `parentNew` と `parentTitle` で子と一緒に 1 回で書く
- **画面のタスクの書き込みは見た版を送る**：`new` と、見せている行の `rev` を送り、違えば 409 で読み直す（答えの `tasks` を `pages` に入れるのは `taskWrites` だけ）。CLI は `--new` のときだけ `new` を送り、`rev` は送らない
