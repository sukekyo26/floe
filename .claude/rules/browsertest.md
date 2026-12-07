---
paths:
  - "internal/{browsertest,servetest}/**"
  - ".github/**"
  - "justfile"
---

# ブラウザのテストと CI

- **ブラウザのテストは `internal/browsertest` に置き、CI の組は選ばない**（`just test-browser` が機械で分ける）：サーバーは `internal/servetest` で本当のポートに起こし、publish は CLI（`cli.Run`）で行う。組が 8 分を超えた注記が出たら、justfile の `browser_rest_jobs` を増やす（`LIMIT:`）
- **テストの名前の頭は `TestLookRule`・`TestUI…`・`TestRendered…`**：ファイルの名前も同じ頭にする。`TestNames`
- **偽の一覧は、偽にするページを開く前に `(*browser).stub`**：開いた後に偽の答えを替えるときは偽の一覧を替えて `reread` し、本物の答えを止める・古くするのは `holdReads`・`staleReads`
- **動きは `settled`・`still`・`until` で待ち、決まった時間の sleep で待たない**：期待を知らずに読むなら `settled`、止まるのを待つだけなら `still`、期待の値まで待つなら `until`（Go の側で読む条件は `untilGo`）
- **操作の後は結果の DOM を `until` で待つ**：変わらないことと読みそのものを確かめるときだけ、`acted`・`untilRead` で読みの数と書き込みの記録を待つ
- **画面だけで確かめる**：管理ページのテストは、ページの関数・変数を読まず呼ばず、クラスで選ばず、状態は `aria-*`・`data-*` で読む。`TestScreenOnly`
- **入力は `fill`**：欄に字を入れるのは `fill`。`.value =` と作った `input` イベントは React に届かない
- **Chrome は版を決めて入れる**：CI の Chrome の版は go-ci.yml の `CHROME_VERSION` 1 か所で、上げるのは手で
