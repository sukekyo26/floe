---
paths:
  - "internal/{schema,kit,draw,tmpl,doc,rules,page}/**"
  - "internal/cli/own.go"
  - "internal/cli/own_cmds.go"
---

# 部品・テンプレート・kit・描く所

- **schema の形はコンパイルした木から取る**：schema の JSON を自前で辿らない。生の JSON を見るのは、`$schema`・`$id` の確かめと `read` の字句の確かめと、名前の並び（根・`$defs` の直下・`properties`）に名前を足すだけの写しだけ
- **歩くのは `Follow` と `Walk`**：schema の木は全部の欄を辿る `every` か `schema.Follow` の繰り返しで、データの値は `schema.(*Compiled).Walk` だけで歩き、検査ごとに歩き方を書き分けない
- **項目の検査は `checkNode` に足す**：テンプレートも部品も共有の schema も `checkOwn` の同じ歩きで走り、部品に写さない
- **part.html の `.` は描いた後の値**：描く前の字は関数 `written` で読み、比べるか字のまま描く（Markdown や HTML として描かない）
- **部品だけの format の決まりは作らない**：部品の schema も、テンプレートと同じ floe の format（html・markdown・image）を取る
- **部品は見出しを描かない**：題は `class="title"` の要素で書く。`TestEveryPartDrawsEveryPart`
- **描いたページは x/net/html の木で確かめて書く**：データの html の項目を断る判断は描いたページの木（`html.Parse` 1 回）だけで決め、項目の文だけを読んで判断しない（svg・math の中でブラウザと読みが違う）。確かめた木を直して `html.Render` で書き（確かめた木と書き出す木を同じにする）、正規表現は CSS の `</style` の書き換えだけに使う
- **kit の `read` は値を作るだけ、決まりは `check`**：kit の外で Kit を作れるのは `Load` と `Floe()` だけ。floe のものの `check` はテストで走らせる
- **読んだ Kit は変えない**：`Floe()` の値をプロセス全体で共有するので、`Kit` は欄を外へ出さず `[]byte` も写しを返し、重ねる・除くときは新しい `Kit` を作り、描くときは `Template.Page`・`Part.Page` の写しを Execute し、`read` の後で Kit の map に書かない（初めて使うときに作る値は `read` が `sync.OnceValues` で用意する）
- **show が出すのは読んだファイル**：`readFile` が書き留めたものだけを、種類ごとの並び 1 つで出す（ヘルプの絵だけに読む `example.ja.yaml` は出さない。`kit.ShowsFile`）。`TestShowLeavesJa`
- **stack は書いた部品を全部描く**：part.html に部品の種類を書き並べない。`TestEveryPartDrawsEveryPart`・`TestStackTakesAny`
- **Markdown の欄は部品 text にしない**：テンプレート・部品の自分の Markdown の欄は format markdown にし、部品 text（`kit.TextPart`）にするのは同じ項目に部品の並びを持つ欄だけ
- **組み込みのテンプレートは汎用**：floe の開発の流れだけの段を決まった段にせず、必須は、その文書が成り立たない段だけにする。見本の題材は仕組みの単純なふつうのソフトウェアの仕事にし、runbook・postmortem のコマンドは動かすか公式の文書で確かめたものだけ
- **report の見本はよく使う部品だけ**：部品を足しても report の example.yaml・example.ja.yaml には足さない
- **組み込みは schema だけで断る**：checks.yaml を持たず、見れば分かる誤りは `LIMIT:` にする
- **テンプレートが自分の段へリンクする id は page.html が付ける**：見出しの字が決まっている段は見出しに、書き手が見出しを書く段は段の要素に、言語によらず、見出しの字から作れない `.` を含む id（`section.0`）で付ける
- **Go に写した CSS の値は両方直す**：部品の座標を Go で計算するときは、part.css の字の大きさ・高さ・幅を Go の定数に写し、片方を変えたら両方直す。`TestRenderedChart`
- **表示のパスは `under` を通す**：自分のもの（ディスク）のパスは OS の区切り、埋め込みの名前は OS によらず `/`、`fs.FS` に渡す名前は `path.Join`
