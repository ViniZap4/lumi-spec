# Search (`vectors/search`)

What a text search finds, on every surface that has one: the server, the clients, `lumi op search`. Normative
text: SPEC.md (umbrella), "Note files", NF15.

Each case of `cases.json` is a small book (`notes`: path → whole file), a `query` and `expect`, the paths found.
Compare them as a set: the order on screen, snippets and scores are each surface's own. The terminal's search
bar may tell capitals apart when the query has one; it then skips `capitals` and `accents-in-the-query`.

Whether a word is found in the middle of another is not pinned.

Go reference: `Finds` in `go/notefile/search.go`.
