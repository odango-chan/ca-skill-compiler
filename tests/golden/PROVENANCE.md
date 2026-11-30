# CA-SL 1.6.0 golden cases — vendored provenance

This directory contains a **byte-exact** copy of the 24 declarative semantic
golden cases published by the CA-SL Publisher. It is test input, not a Compiler
claim.

| Item | Value |
|---|---|
| Release | `ca-skills` `ca-sl-1.6.0` |
| Release commit | `ce6301fd83f7e214044c7c13c3dcc400a6ec0b95` |
| Release asset | `ca-sl-1.6.0-language.zip` |
| Asset SHA-256 | `282c08848a2a71f5bddb84745902069229f427c8b1d6ec735f428f8c681a41c0` |
| Asset path | `tests/golden/ca-sl-1.6.0/golden-cases.json` |
| File SHA-256 | `092667805567c931f9b3f58db95d00e3f6461bd15f11d7128c2989f5a6c3516b` |
| Case count | 24 |
| `goldenVersion` | `1.6.0` |

Rules:

- The file is never edited. `golden_test.go` recomputes the SHA-256 and fails if
  it differs.
- Expected outcomes are not adjusted to match the implementation.
- Cases outside Compiler static scope are reported as `NOT_APPLICABLE_HOST` or
  `BLOCKED_SR031`, never as PASS.