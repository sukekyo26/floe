---
paths:
  - "**/*.go"
---

# 誤りの出し方

- **作る・包む**：ユーザーが直せる誤りは `usererr.Error`、ライブラリの誤りは `usererr.Library` で包む（ライブラリの文が直し方も場所も言わないときだけ、別のライブラリの文か floe の文に替えてよい）。`fmt.Errorf` は floe の中のもの（埋め込みのファイル、floe の不具合）の失敗だけに使う
- **文を足さない**：usererr の誤りを `fmt.Errorf` で包んで文を足さない（`Tell` は包んだ側の文を言わない）。場所や名前は usererr の引数か場所に入れる
- **出力の全体の誤り**：どの入力を直しても消えない誤り（アイコン集が無い、設定のディレクトリの誤り）は `usererr.NewWhole` で作り、並べ替えの仕組みを足さない
- **場所を付ける**：場所は作る関数か `(*Error).PlacedAt`・`PlacedIn` でだけ付け、欄は `File()`・`Line()`・`Column()`・`At()` で読む。誤りを `Key`・`Args` から作り直して場所を付けない（印が落ちる）
- **ファイル全体の誤りはファイルだけに**：書いた値に着かない誤り（根を指す、1 歩目の鍵が書かれていない、空のファイル）と、1 つの所に置けない誤りは、行と列を付けない（その行の誤りに見える）。書いた値を探すのは `yamlpos.Locate`、データファイルと図の spec の頭は `yamlpos.ParseMap` で読む
- **書いた値の置き場所は `yamlpos.OfValue` が決める**：`Locate` が探した値も AST を歩く所も、それを通す
- **描くときの誤りの場所は `draw` が置く**：floe の失敗（`kit.ErrFunc`）は文の頭も切らずに出し、ほかは文の頭を切り、後ろのライブラリの言葉を変えない。値の中の誤りを返す部品の関数は引数を取らず、`At` を部品の値の根からの JSON ポインタにして返す
- **テンプレートの誤りの場所**：text/template の文の頭を読むのは `textpos.OfTemplate` だけで、読んだ場所は `Line`・`Column` に入れ、文に残さない
- **CLI の誤り**：コマンド行の誤りは、cobra の文に `cli_usage` を添える。引数を取らないコマンドは `Args` を書かない（`wrap` が子の有無で入れる）。`TestNoArgsWords`
- **URL 名の断りは消す操作を勧めない**：`store_slug_*` の文に `--force`・`floe rm` を書かない。`TestSlugRefusals`
- **読めない・書けない誤り**：floe がユーザーのために使うパスの下のファイルは、`usererr.CannotRead`・`CannotWrite` で言い、呼び出し元は言い換えない（ふつうのファイルでないもの、手元のドライブでないパスも、この 2 つが見分ける）。読む根のディレクトリが開けないときも `CannotRead`
- **警告の出し方**：警告も `*usererr.Error` で作り、誤りと同じ関数で場所を付けるが、`error` にも `usererr.List` にも入れず、`[]*usererr.Error` の別の返り値で運ぶ。描いた後に断るとき（publish の 409 など）は `usererr.WithWarnings` で警告を添え、CLI は `Run` の出口で 1 回出す
- **出す**：誤りを言葉にするのは `usererr.Tell`、並べるのは `Report.Render` だけ
- **目録の鍵は英語と日本語の両方に、使うコードと同じ PR で入れる**。`TestCatalogsMatchEnglish`
