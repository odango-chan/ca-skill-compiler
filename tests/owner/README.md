# Real MAS Owner 1.6.0 consumption

This gate consumes the **real** `env-openamsm` Release `owner-mas-1.6.0`
(tag commit `989e064cc02d4851d1e334a226bbcfd37524d5a3`) and runs the full
`/2` pipeline: Check → Capability Link → Build → Verify.

## What is real, what is derived

- **Real:** the Owner release package (`manifest.json`,
  `capability-contracts.yaml`, `tool-catalog.yaml`, `schemas/*.json`).
  22 Capability / 22 public Callable, `openamsm.mas-publication/v2`,
  `languageTarget=connectionagent.io/v1.6.0`.
- **Derived, TEST_FIXTURE_ONLY:** the `connectionagent.io/interface-package/2`
  manifest. EC02 §5.1.1 says the Compiler consumes a Publisher-produced
  Interface Package, and the `ca-client-tools` 1.6.0 Publisher is not released.
  The test normalizes the real Owner package into that manifest locally.
  It must not be cited as a formal Publisher Interface Package, and it does not
  change G0-06.

## Assertions

- Owner publication identity and 22/22 public counts.
- Every Capability has exactly one Callable; every Callable appears in one
  Capability; effect/owner agree between capability and tool-catalog.
- Build produces exactly 22 `capabilityBindings`, 22 Callable exports and 44
  Schema exports in the dependency closure.
- The artifact manifest contains no `sha256`/`digest`, and `Verify` passes.

## Command

```bash
# unzip openamsm-mas-owner-1.6.0.zip into a directory first
GOWORK=off OWNER_MAS_PACKAGE=/path/to/openamsm-mas-owner-1.6.0 \
  go test ./tests/owner -count=1 -v
```

Without `OWNER_MAS_PACKAGE` the test is **skipped / NOT_RUN**, never PASS.