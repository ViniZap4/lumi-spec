# device-flow

lumi's device authorization flow for the TUI and the CLI (docs/SPEC-ENTERPRISE.md §11). Go reference: `go/deviceflow` (`Code.Step`, `Limiter.Verify`, `NormalizeUserCode`, `FormatUserCode`). Consumers: the server (`POST /api/auth/device/code`, `/device/token`, `/device/verify`, `/device/approve`, `/device/deny`) and the TUI's `lumi login --sso` poller.

- `flow.json`: each case starts from a fresh code (`pending`, interval 5 s, expires at 600 s) and runs events `{t, op}` with `op` = `poll`, `poll_unknown` (another, unknown device code), `approve` (with `user`) or `deny`. Each event expects the answer (`result`, and `user` with a `token`) and the code's `state` and `interval` afterwards. A live code (`pending`, `approved`, `denied`) expires at `t ≥ 600`. A poll earlier than the last poll plus the interval answers `slow_down` and adds 5 s; every poll updates the last poll time.
- `ratelimit.json`: one approving session's verify attempts `{t, valid}` → `ok`, `invalid_user_code` or `rate_limited`. Failures count for 600 s; with 5 in the window every attempt is `rate_limited` and is not counted.
- `usercode.json`: user input → the normalised 8-letter code or `null`. Upper-case, drop `-` and spaces, every other character must be in `BCDFGHJKLMNPQRSTVWXZ`.
