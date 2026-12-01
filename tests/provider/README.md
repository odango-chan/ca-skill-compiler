# Real Provider 2.0.0-rc.1 candidate consumption

This gate consumes the **real** `ca-client-tools` staged Provider candidate
package (`provider-2.0.0-rc.1`) through the Compiler `/2` pipeline:
Check → Capability Link → Build → Verify.

## What is real, what is derived

- **Real:** the Provider candidate's capability membership
  (`capabilities.json`), Callable identities / kind / effect
  (`tool-catalog.yaml`), and the exact query/output `schemas/*.json` bytes.
- **Derived, TEST_FIXTURE_ONLY:** the `connectionagent.io/interface-package/2`
  manifest wrapper. The current Publisher candidate is still emitted as
  `connectionagent.io/interface-package/v1alpha1` with
  `languageTarget=connectionagent.io/v1alpha5`, and Compiler `/2` has no
  compatibility path for that shape. This test therefore derives the `/2`
  manifest locally, exactly like `tests/owner` derives the Owner Interface
  Package, and labels the result TEST_FIXTURE_ONLY.

It must not be cited as a formal Publisher Interface Package, as Provider 2.0.0
acceptance, or as evidence that G0-06 is satisfied. It is the Compiler-side
consumer evidence that the candidate Capability/Callable/Schema projection is
consumable by `/2` once the Publisher emits `/2` natively.

## Assertions

- Derived `/2` manifest passes `ValidateInterfacePackage`.
- Every candidate Capability has exactly one Callable; every callable
  kind/effect pair is valid (observation ⇒ READ).
- Build produces one Capability binding per candidate Capability with the exact
  Callable id, kind, effect and owner.
- Dependency closure carries the candidate package identity, one Callable export
  per capability and the exact number of Schema exports.
- Host Context binds each candidate Callable input Schema export, and each root
  `required` property is passed as a typed `arguments` value (CA-SL 1.6.0
  §5.3 / §6.2).
- Artifact manifest validates, contains no digest field, and `Verify` passes.

## Command

```bash
# the staged candidate directory, i.e. the one containing package.json
GOWORK=off PROVIDER_RC_PACKAGE=/path/to/provider-2.0.0-rc.1/interface \
  go test ./tests/provider -count=1 -v
```

Without `PROVIDER_RC_PACKAGE` the test is **skipped / NOT_RUN**, never PASS.

## Native Publisher `/2` Interface Package (real, no derivation)

`TestRealPublisherInterfacePackage` consumes the Publisher's **native**
`connectionagent.io/interface-package/2` output byte-for-byte: it decodes the
real `package.json`, validates it with `ValidateInterfacePackage`, binds each
Capability's required Callable inputs from the declared Schema exports, and runs
Build/Verify. Nothing is derived: the manifest is exactly what the Publisher
emitted.

```bash
# the directory containing the Publisher's package.json (its interface/ dir)
GOWORK=off PUBLISHER_INTERFACE_PACKAGE=/path/to/interface-package-2/interface \
  go test ./tests/provider -run TestRealPublisherInterfacePackage -count=1 -v
```

Without `PUBLISHER_INTERFACE_PACKAGE` the test is **skipped / NOT_RUN**. The
Compiler integration workflow checks out the public `ca-client-tools` repository
at a pinned commit, builds its release generator, emits the `/2` package and runs
this gate for real (see `.github/workflows/ca-sl-v1alpha5-wait-ast.yml`).

Passing this gate proves the Publisher package is **consumable**, not Provider
2.0.0 accepted: `G0-06` stays MISSING until a released Provider package is
consumed and independently accepted.
