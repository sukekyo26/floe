---
paths:
  - "internal/{store,server,link,daemon,files,publish}/**"
  - "internal/cli/client.go"
  - "internal/cli/server.go"
---

# 保存先とサーバー

- **保存したページは publish の時に描いた HTML を返す**：開くときに描くのは link したデータファイルだけで、CSP とサンドボックスは HTML に焼き込まない。版を増やすのは publish で中身（データファイルと読んだ画像）が変わったときだけで（rebuild・edit・link は版も `updatedAt` も動かさない）、番号は rm の後に戻りうるので、タブの印は番号と時刻で作る
- **slug・版の番号・meta.json の値をパスにするのは store の `dir`・`copyDir`・`versionFile` だけ**
- **publish は読んだ画像だけを書く**：`kit.ReadImage` が読んだ名前のものだけを保存し、送られても読まなかった名前は書かない（信頼境界）
- **サーバーを止めるのは `POST /api/stop` だけ**：floe のコマンドはシグナルを送らない（名乗る pid は別のプロセスでありうる）。本文の形は変えない（入れ替えの相手の古いビルドが読む）
- **`server.log` に書くのは `floe serve` だけ**：要求ごとの記録は書かない
- **アーカイブは meta.json の `archived` だけで持つ**：立てる・外すのは `Store.Edit` と publish し直し（`newMeta`）だけ。`GET /api/pages` は全部を返し、一覧から外すのは見せる側
- **フォルダは meta.json の `folder` で見分け、開いた所だけ読む**：全体を歩かず、中の HTML を読まない
- **CSP とサンドボックスは返すときに付ける**：ページとその下のファイルはヘッダーで、ヘッダーの無い出口（render・ダウンロード）は `draw` の `withCutOff` が meta で付ける
- **描くものはまとまり 1 つ**：サーバーは読んだ Kit とアイコン集を `Config.Drawing` 1 つで持ち、変われば丸ごと読み直す。ストアに書く描きと download は、描く前に `latest` で見張りを 1 回走らせる
- **API の誤りは `refuse` で返す**：プロトコルの断り（forbidden host など、ユーザーに見せないもの）は英語の固定の文
- **Origin を確かめるのは `check` だけ**：書き込みを GET・HEAD の道に置かない。`TestWritesOfOthers`
- **書き込みの本文は `decodeStrict` で読む**：受ける鍵は型の欄にだけ書き（map で拾わない）、送る型のポインタの欄は `omitzero`。floe のコマンドの要求は `daemon.Request` で組む
- **タグは変えた名前だけを `add`・`remove` で送る**（全部を送ると、ほかの書き手が後から書いた分を消す）
