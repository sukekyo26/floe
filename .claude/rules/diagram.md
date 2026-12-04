---
paths:
  - "internal/diagram/**"
  - "internal/kit/floe/parts/diagram/**"
  - "docs/agents/diagrams.md"
---

# 図（線の動きの作りと数は、コードとその LIMIT が持つ）

- **図の形は schema、配置は Go**：spec の形（鍵・型・値の一覧・要るもの）は部品 diagram の schema.json だけが決め、Go は jsonschema が確かめた値を読む。入口は `diagram.Drawer` で、配置と形の誤りは spec の中の JSON ポインタで返し、配置の誤りを置くのは `tell`
- **1 つの辺に来る n 本の線は辺を n+1 等分した点に置く**：点を決めるのは `sidePoint` だけで、dot・行・bar は真ん中のまま。この数は docs に書かない
- **配置の検査は inspect の 2 桁に寄せた写しで比べる**：基の関数（`overlaps`・`inside`・`crossedBy`・`crossing`）の中では寄せない（遅くなる）。`TestPlacedAsShown`
- **図の字の形は `faceOf(class)` だけが知り、part.css と 1 対 1**。`TestRenderedDiagramFaces`
- **部品 diagram は自分の地を `--bg`、字を `--fg` で塗る**。`TestRenderedDiagramGround`
- **ランダムのテストの個数は `tries` で読む**（`only` で図を名指すものは減らさない）：race のときだけ 1/5 で、下限と割合は全部の個数のときだけ、上限は 1/5 でも見る
- **raw の色は default の palette.css の色の変数と tone の変数で書かせる**：部品の class・`data-floe-look`・`data-floe-part`・テーマだけの変数は勧めない。`TestRenderedFragment`
- **1 色のアイコンはマスクで描き、色は `<use class="icon">` の `color`**：tone を断るのは `addIcon`（名前を解いた後でしか分からない）。`TestRenderedIconTone`
