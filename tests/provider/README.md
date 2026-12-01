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

## SR-031 interim Schema-only `/2` bridge (real Source Bundle path)

`TestRealSR031SchemaOnlyPackage` consumes a Schema-only
`connectionagent.io/interface-package/2` package derived by the pinned
`ca-skills` SR-031 bridge (`scripts/sr031_schema_only_package.py`) from a built
OpenAPI Source Bundle: one `schema` export selects the audited OpenAPI 3.0
requestBody root via an exact `#/components/schemas/...` pointer, and every
audited YAML document is declared in `files[]` byte-for-byte. The test links the
external requestSchema root through the pinned snapshot and runs Check/Build/
Verify (rootDialect, pinned resources, no digest, no original YAML in artifact
outputs).

```bash
GOWORK=off SR031_INTERFACE_PACKAGE=/path/to/sr031-interface-package \
  go test ./tests/provider -run TestRealSR031SchemaOnlyPackage -count=1 -v
```

Without `SR031_INTERFACE_PACKAGE` the test is **skipped / NOT_RUN**. The 3GPP YAML
documents are not redistributed in this repository; the integration workflow
builds the same package from the pinned `ca-skills` **synthetic fixture** and
consumes it for real (`synthetic` bytes, real code path).

This bridge is an **interim** consumer shape: it does not freeze an SR-031
Source Bundle dependency kind, it is not SR-031 product acceptance, and it does
not change AC-013-06/07.

## Cross-producer `/2` loop (Publisher + SR-031 in one Skill)

`TestCrossProducerAPIConsumptionLoop` consumes **both** producers in a single
Skill: a Publisher Capability/Callable from the native
`connectionagent.io/interface-package/2` package, plus an external OpenAPI 3.0
`requestSchema` root from the interim SR-031 Schema-only bridge. It proves the
Compiler can Build/Verify a Skill whose dependencies come from two different
publishers, with both dependency closures, the OAS3 root descriptor and the
Capability bindings validated together.

```bash
GOWORK=off \
  PUBLISHER_INTERFACE_PACKAGE=/path/to/interface-package-2/interface \
  SR031_INTERFACE_PACKAGE=/path/to/sr031-interface-package \
  go test ./tests/provider -run TestCrossProducerAPIConsumptionLoop -count=1 -v
```

When `ARTIFACT_HANDOFF_DIR` is also set, the gate writes the deterministic
Build/Verify artifact tree plus a `provenance.json` for Runtime-side consumer
tests (TEST_FIXTURE_ONLY handoff, not a Golden or release). `COMPILER_COMMIT`,
when set, pins which Compiler contract commit produced the handoff (CI sets a
fixed commit rather than the PR head, so comparison stays deterministic). CI
uploads this as the `compiler-api2-artifact-handoff` artifact. The drift guard
lives in the Runtime repository CI because `ca-runtime` is private and cannot be
checked out from this public repository.

Without both variables the test is **skipped / NOT_RUN**. The integration
workflow builds both synthetic packages (pinned `ca-client-tools` +
`ca-skills`) and runs the loop for real. Passing it proves consumability of the
combined `/2` hand-off, not Provider 2.0.0 acceptance and not SR-031 release.
