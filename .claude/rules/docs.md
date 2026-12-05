---
paths:
  - "docs/agents/*.md"
  - "docs/docs.go"
---

# floe が出す docs

- **CLI が出す docs は `docs/agents/` に英語だけで置く**（`.ja.md` を作らない）。`TestAgentDocs`
- **floe が出す docs はほかの docs へリンクしない**：ほかの docs は、それを出すコマンドと節の名前で書く。`TestGuideDocLinks`
- **`docs/agents/` の md は、エージェントが読むリファレンスとして書く**：変数・ファイル・コマンドは名前・置く所・何が変わるか・既定の値の表にし、`MUST` / `MUST NOT` は floe が断るものにだけ使い、壊れる仕組みは行動を先に理由をかっこで書く。floe のテーマや部品の好みの決まり、一般知識、例え話、要らない組み込みの参照は書かない。
- **`docs/agents/` の強調は節の名前だけ**：`*…*` は、どれかの doc の見出しを指すときだけ使う。`TestAgentDocEmphasis`
- **guide.md の `### Ask after publishing` は設定の「ページをタスクに載せる」が切だと外れ、answers.md の `## The user tells you` と `## Wait for answers` は設定の回答の待ち方でどちらかが外れる**：ほかの節から名指さず、外しても前後がつながる形にし、tasks.md には聞く決まりを書かない。`TestGuideWithoutAsk`
