# fedfiles

Attachments in federation, normative in [`docs/SPEC-ENTERPRISE.md`](../../../docs/SPEC-ENTERPRISE.md) §14.8 (LUMI-348, wave E10). Reference: [`go/fedfiles`](../../go/fedfiles) (stdlib only; it reuses the `go/ops` link scanner and resolver).

| File | Proves |
|---|---|
| `refs.json` | §14.8.1 rule 4: a note's body and frontmatter plus the book's paths → the attachment paths it references, sorted. Wikilinks and embeds resolve by the shortest-path rule of [`links`](../links) with no extension guessing (`![[foto]]` is not `foto.png`); markdown links and images resolve exactly, relative to the note's folder (`/` is the book root). Fenced code and code spans hold no links. External URLs, `lumi://`, notes, missing targets and files off the allowlist never count. Frontmatter: `[[t]]` as a wikilink, a whole `[x](d)` as a markdown link, any other string without a scheme as a wikilink target; list items likewise; nested maps, numbers and booleans are ignored. |
| `eligibility.json` | §14.8.1: the eligible set `E(L)` of one link, with one reason per excluded file. |
| `frames.json` | §14.8.3: encode and decode of frames 13–19 (`hex` is the whole frame, type first), the wire codes (`enums`), the caps, and the decode errors `truncated`, `cap`, `invalid`. `decode_only` cases are not re-encoded (trailing bytes are ignored). Long runs are written as `{repeat, count}` segments in `hex` and `data`. |
| `transfer.json` | §14.8.4 and §14.8.8: the 64 KiB chunks a sender answers a want with; the resume decision for a partial at a reopening; the receiver's checks in order and the `fileAck` they produce. |

## Eligibility

A case gives the link (`proto`, `files` switch, `mode`, `sealed`), home's restricted folder `rules` (prefixes ending in `/`, allow rows with a `subject` and a `level`), the `sent_folders` of the peer's control document, the `peer_subjects` (`user:x@peer`, `group:g@peer`), the follower's `held_folders` and the paths it already `received` on this link, the `notes` (with `hidden` on this link and `deleted`) and every non-note `file` of the book. The runner:

1. Picks a link-wide reason, in this order: `sealed`, `publish` (publish links carry none, E10c), `proto` (below 4), `disabled` (switch off). If one applies, every file gets it.
2. Computes the level of a path on the link (§14.3, the server's `remoteLevel`): no matching rule → carried; below protocol 3 → none; a matching rule missing from `sent_folders` → none; otherwise, for each peer subject, the minimum over every matching rule of that subject's best row, then the best over subjects. Prefixes match case-insensitively. `carries(p)` is a level of at least `read`.
3. Collects the references (`refs.json` rules) of every note that is carried, not hidden and not deleted, resolving against every path of the book (deleted notes excluded).
4. Classifies each file, first match wins: `type` (fails `files.ValidatePath` or the allowlist: notes, `.svg`, dot paths), `not_carried` (its own path), `unreferenced` (no carried note references it, orphans included), `held` (under a held folder and not yet received: the follower does not fetch it until the folder settles; one it already holds stays).

`expect.eligible` is sorted by code point; `expect.excluded` names every other file.

## Transfer

- `chunks`: a want `{offset, length}` → the chunks, in order, 64 KiB each but the last.
- `resume`: a partial `{size, have, age_seconds, in_manifest}` → `discard` (24 h old or more, out of home's manifest, or longer than announced), `verify` (complete; a zero-byte file too) or `want` from `have`, at most 4 MiB.
- `receive`: at the announce, before any transfer, `path` (the receiver's own `ValidatePath`), `type` (its own allowlist), `too_large` (above `max_file_bytes`), `quota` (`used_bytes + size > quota_bytes`; `used_bytes` excludes the path being replaced). Each chunk must start at the partial's length and not pass the announced size, else `integrity`. At the last byte: size and SHA-256 (`integrity`), then `sniff_ok` (`type`), then the scan hook: `rejected` → `scan`, `error` → `pending` (kept out and retried, fail closed), `none` or `clean` → `present`.

Consumers: the server's federation relay (`TestFederation_Attachment*`, §14.8.11). The hex and hashes were produced by an independent generator and checked against `go/fedfiles` (`go test ./fedfiles`).
