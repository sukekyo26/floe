---
paths:
  - "**/*_unix.go"
  - "**/*_windows.go"
  - "**/*_test.go"
  - "internal/{files,daemon,testfs}/**"
---

# OS ごとのコード

- **OS ごとのファイルは対にする**：Unix と Windows で違う所は `<名>_unix.go`（`//go:build unix`）と `<名>_windows.go` に、同じ名前と署名で、OS の API を呼ぶ最小の関数と OS で値の違う定数だけを置く。判定・誤りの言葉・分岐は共通のファイルに置き、Unix と Windows を `runtime.GOOS` で分けない
- **OS で違うテストの準備は `internal/testfs`**：FIFO・待たないロック・symlink・junction は testfs の道具で作り（作れない OS や権限ではスキップする）、`syscall`・`x/sys` を直に書かない（期待する誤りの値 `syscall.ENOENT` などは書いてよい）。Windows でコンパイルできないテストは `_unix_test.go` に置く
- **Windows で飛ばすのは期待そのものが Unix のものだけ**（`testfs.UnixOnly`）：Windows で落ちる本体の不具合は直す（`LIMIT:` にした違いは、対の `_windows_test.go` で今の動きを確かめれば飛ばしてよい）。準備だけが Unix のものならそこをサブテストに分け、パッケージごと飛ばさない（`internal/browsertest` だけは Windows のジョブが外す）
- **改行は LF**：`.gitattributes` が決める。わざと CRLF・BOM・UTF-8 でないバイト列を持つ testdata には `-text` を付ける
