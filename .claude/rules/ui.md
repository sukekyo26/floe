---
paths:
  - "internal/ui/**"
  - "internal/pagediff/**"
  - "internal/server/pages.go"
  - "internal/server/api.go"
  - "internal/store/reads.go"
---

# 管理ページと枠

- **共通の部品を先に探す**：画面の部品は、描く前に `internal/ui/web/src/components` と各 `features` の共通のものを探し、描けるならそれで描く。
- **web を触ったら `dist` を作り直してコミットする**：`just web-build` の `dist` を同じ PR に入れ、push の前に `just web-check` と `just web-build-check` を通す（`just ci` はコミットした `dist` を試すので、作り直し忘れに気付かない）。
- **未読の鍵は meta.json の `id`**：slug では持たず、ページの `id` を消す操作は、同じ lock の中でページより先に `forgetRead` で記録を消す。読んだ印は、サーバーが返した版の印と枠の持つ slug で `POST /api/pages/{slug}/read` に送る（一覧の印は送らない）。
- **ページの中身とタブの印**：印は中身の前に取る。返すページはサーバーへのつなぎを持ち続けない（Chrome は 1 つのサーバーに 6 本まで）。
- **ページと枠の知らせ**：枠は自分の iframe の、origin が `null` で道が自分の開いた URL と合う知らせだけを受け、slug は自分の持つ値から決める。ページから受けるのは移る・開く知らせだけで、ページへ送るのは道と版の合う `pageServed` の後に、origin を名指して。`TestUIFindTrap`
- **起動の値は `reactPage` だけが入れる**：React の HTML（`web/dist`）を html/template に通さない。
- **管理ページの URL**：画面の URL の鍵を読む・組むのは `utils/page-urls.ts`、今のタブの URL を読む・書き換える・離れるのは `lib/url.ts` だけ（oxlint が守る）。API の問い合わせの URL はこれと別で、要求を送るファイルで組み、そのファイルを `.oxlintrc.json` の `lib/tasks.ts` の override に足す。
- **版**：ページの URL は `pageHref`・`rawHref`・`diffHref`・`downloadHref` で作り、`?v=` を JS で読まない。版を選んで見ている間は最新を既読にしない。
- **版の差分のページの HTML はサンドボックスの枠（`?raw&v=&from=`）の中だけで見せる**：管理ページは `pagediff.Diff` の字の答えを `textContent` で描く。
- **幅と畳んだかは `localStorage` にだけ持つ**。
- **一覧は押している間に作り直さない**：`#list` やピンの並びを押してから 2 秒（離すまで）は、問い合わせと `pages.load` で行を作り直さない（押下と離す間に作り直すと、Chrome は `click` も `dblclick` も出さない）。操作が呼ぶ `load` は止めない。
- **要求は `lib/api-client.ts` を通し、一覧は `pages.load` だけが読む**：`TestUILoadOrder`
- **行は `Rows` で描き、`moveRow`・`order` は描いた行を読む**：画面ごとの分岐を足さない。
- **タスクの書き込み**：ページを別のタスクへ移す書き込みは、送る前に `moveAsk` で聞く。カテゴリは名前を変えない。`TestUITaskEdit`
- **管理ページの色・角・字の大きさは `index.css` の `@theme` の変数だけで書く**：例外はプロジェクトの色の `TINT_VARS` と、アイコンの検索のロゴの `--brand`。暗い画面と `color-scheme` は作らない。`TestUIColors`
- **モーダル**：`close()` を直に呼ばない。書き込みの間は `useHold` で止め、送るボタンの `disabled` を出し入れしない。`TestUIDialogClose`・`TestUIDialogTwice`・`TestUIModalFocusBack`・`TestUIDialogHold`
- **二度押しは `pressOnce` で止める**：`Set` や旗を別に持たない。`TestUIPressOnce`
- **素の `<a>` を書かない**：Tailwind の preflight が下線を外すので、文の中のリンクは `TextLink`。`TestLinksOfAShape`
- **見本の絵の鍵**：見本の描きに入力を足すときは、kit の世代で変わらないものなら `samples` の鍵に足す（足さないと古い絵を返す）。`TestSamplesKept`
