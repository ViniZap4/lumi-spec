# events

Outbound webhook signatures, normative in [`docs/SPEC-EVENTS.md`](../../../docs/SPEC-EVENTS.md) §4. Reference: [`go/events`](../../go/events) (stdlib only).

| File | Proves |
|---|---|
| `signature.json` | `sign`: secrets (newest first), `webhook-id`, `webhook-timestamp` and the body bytes → the `webhook-signature` header, including the published Standard Webhooks example (interop) and a rotation overlap with two signatures. `verify`: what a receiver answers (`ok`, `malformed`, `out_of_window`, `bad_signature`, `duplicate`) for altered bodies, ids and timestamps, the ±300 s window (300 s is accepted, 301 s is refused), rotation from either side, unknown versions and `webhook-id` dedupe, which runs only after the signature passes. |

Rules a runner applies:
- The key is the base64 decode of the secret after `whsec_`. The signed bytes are `id + "." + timestamp + "." + body`, with the body as its exact UTF-8 bytes (lumi sends canonical JSON: keys sorted, no insignificant whitespace).
- The header holds one `v1,<base64>` per active secret, separated by one space, newest first. A receiver accepts when any `v1` entry matches any key it holds; other versions are ignored. Compare in constant time.
- `seen` lists ids the receiver already accepted.

Consumers: the server (signing, `TestWebhooks_*` in SPEC-EVENTS §13) and the TUI (`lumi webhooks listen`). The vectors were produced by an independent implementation and checked against `go/events` (`go test ./events`).

Later files (SPEC-EVENTS §15): `destinations.json`, `backoff.json`, `filter.json`, `payload.json`, `coalesce.json`, `retention.json`.
