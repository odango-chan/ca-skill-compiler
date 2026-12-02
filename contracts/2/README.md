# CA Skill Compiler — `/2` compiler-owned contracts

**Status: FROZEN (Gate B contract freeze). This is a contract freeze only; it is not a Compiler 3.0.0 release, downstream product qualification, or substitute for the Next SR-013 governance record.**

This directory holds the single Compiler-owned machine contract family for the only
new language target, CA-SL 1.6.0. The API identities are not chosen here: they are
already fixed by Next central design (EC02 §5.1.1, SR-013 §5.1). This directory only
turns those identities into versioned JSON Schema, Go DTO and Golden.

| Contract | `apiVersion` | Schema |
|---|---|---|
| BuildRequest | `connectionagent.io/compiler-build-request/2` | `build-request.schema.json` |
| BuildResult | `connectionagent.io/compiler-build-result/2` | `build-result.schema.json` |
| DependencyInspection | `connectionagent.io/compiler-dependency-inspection/2` | `dependency-inspection.schema.json` |
| Runtime Artifact Manifest | `connectionagent.io/compiler-artifact/2` | `artifact-manifest.schema.json` |
| Interface Package (dependency input) | `connectionagent.io/interface-package/2` | `interface-package.schema.json` |

`languageTarget` is always `connectionagent.io/v1.6.0`. The Compiler product release
for this contract family is `3.0.0` (EC02 §5.1.1). There is no `v1alpha5` fallback,
no version dispatch, no alias and no migration path: a request with any other
`apiVersion` or `languageTarget` fails closed, and every object is
`additionalProperties: false` so unknown fields are rejected.

The family is also machine-described: [`contract-package.json`](contract-package.json)
lists the five contracts, their `apiVersion`, schema `$id` and the
`FROZEN` status. A Provider / Publisher consumption guide is in
[`PROVIDER-HANDOFF.md`](PROVIDER-HANDOFF.md). `internal/api2/contract_package_test.go`
fails if the index, the schemas and the Go constants disagree, if a schema on disk
is missing from the index, or if a digest field appears.

`DependencyInspection /2` is a public capability of both the native `skillc2`
CLI and the `skillc2-wasm` entry point. The real-Chromium harness compares both
`BuildResult`/artifact bytes and the `DependencyInspection` projection between
Native and the WASM Worker; there is no Native-only inspection carve-out.

## Normative sources

- Next design snapshot `ca-agent-next@a309537630c7c481208771147c3ea2a318144592`:
  [EC02 Compiler](https://github.com/odango-chan/ca-agent-next/blob/a309537630c7c481208771147c3ea2a318144592/docs/%E8%AE%BE%E8%AE%A1%E8%AF%B4%E6%98%8E%E4%B9%A6/EC02-Compiler/Compiler%E8%AE%BE%E8%AE%A1%E8%AF%B4%E6%98%8E%E4%B9%A6.md)
  §5.1.1, §5.2, §5.3, §6, §10; [SR-013](https://github.com/odango-chan/ca-agent-next/blob/a309537630c7c481208771147c3ea2a318144592/docs/SR/SR-013-Compiler%E5%B7%B2%E6%A3%80%E6%9F%A5when%E4%B8%8E%E5%8F%91%E5%B8%83%E4%BA%A7%E7%89%A9.md)
  §5–§8, §13.
- CA-SL 1.6.0 Publisher release `ca-sl-1.6.0` (`ce6301fd83f7e214044c7c13c3dcc400a6ec0b95`):
  `contracts/ca-sl-1.6.0/author-profile.json` and the four author-structure Schemas.
- MAS Owner 1.6.0 release `owner-mas-1.6.0` (tag commit `989e064cc02d4851d1e334a226bbcfd37524d5a3`):
  a *source* for a Publisher-produced Interface Package. The Owner `/2` Schemas under
  its `publication/` directory are the Owner's own DTOs and are **not** reused as
  Compiler `/2` DTOs.

## No digest, no signature

These contracts deliberately define **no** `sha256`, `sourceDigest`,
`dependencyDigest`, `packageDigest`, checksum, signature or trust registry. That is
a design decision, not an omission (SR-013 §5.3). Exact dependency identity is the
logical tuple:

```text
(dependencyId, stablePackageId, version, publisher.id, publisher.kind, languageTarget)
```

plus the immutable snapshot bytes supplied by the caller. The Compiler never fetches,
resolves a floating version, or recomputes a content digest to "prove" identity. The
Owner release package does carry its own `sha256` fields; those belong to the Owner's
publication contract and must not be copied into Compiler outputs.

## Dependency model

The Skill author writes only an alias and a stable package id
(`dependencies: {mas: urn:openamsm:mas:tool-contracts}`), never a version, URL,
branch, Callable id or backend operation id. `BuildRequest.resolvedDependencies[]`
pins the exact snapshot the caller resolved. The Compiler:

1. requires one resolved snapshot per declared alias;
2. requires the snapshot `stablePackageId`, `version` and `publisher` (`id` and
   `kind`) to equal the Interface Package manifest values, and the manifest
   `languageTarget` to equal `connectionagent.io/v1.6.0`;
3. reads the Interface Package manifest named by `interfacePackagePath` from that
   snapshot and requires every manifest `files[].path` to exist in the snapshot;
4. rejects any `kind` other than `interface-package` — OAS3 Source Bundle
   dependencies remain BLOCKED on SR-031 and are **not** guessed here.

An Interface Package is produced by the Publisher (`ca-client-tools`), not by the
Owner or Provider directly (EC02 §5.1.1). A Schema-only Interface Package exports
schemas and nothing else: zero Capability and zero Callable exports are legal and
must not be read as "no schema dependencies". Such a package must export at least
one `schema` and must not export `evidenceGuarantee`; an empty package, an
evidence-only package and a schema+evidence package are rejected, never
misreported as schema-only.

When several Skills in one BuildRequest reference the same dependency identity,
their closure projections are unioned (Callable and Schema exports merged and
sorted). A conflicting identity tuple or export identity for the same alias
fails the Build.

### Context dependencies

`Contract.contexts` maps a Context name to `<alias>::<schemaId>`:

```yaml
dependencies:
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
```

The alias must be declared by the same Contract and the snapshot must export that
exact Schema id. Context names must be unique inside one Skill; the same Schema
export may legitimately back more than one Context name (for example two roles
sharing one Schema type). A `Procedure.inputs` value must be an exact
`context.<name>[.<path>]` whose path exists in the exported Schema (local `$ref`
closure included). A Context dependency never creates a Capability grant or
Callable binding, and a Schema-only dependency is never required to export a
Capability.

### Script Registry

`scripts/manifest.yaml` is the single local Script registry (CA-SL 1.6.0 §8.2). The
Compiler validates its structure, files, entrypoints, purpose and local G.4 Schema
closures, and binds every static reference:

- `operation.script` must name a registry entry with `purpose=transform`; its named
  arguments are bound to that entry's `inputSchema` exactly like Capability arguments
  (required keys, unknown keys, literal types, SourcePath presence/nullability).
- A Predicate `evaluator.type=script` must name a registry entry with
  `purpose=predicate`; its `inputSchema` must describe every declared business
  parameter plus the reserved Host-injected `evidence` projection
  `{parameter: {refs: string[]}}`. `evidence` cannot be a business parameter name.
- A `transform` entry requires `outputSchema`; a `predicate` entry must not declare
  one. Unregistered IDs, purpose mismatches, escaping paths, missing files/Schemas,
  open or unresolved G.4 closures and unknown fields fail closed.
- Only referenced entries enter the Runtime Artifact. The exact Script bytes are
  emitted under `skills/<skill>/compiled/scripts/<scriptId>.py`, and the input/output
  Schema closures are emitted as canonical G.4 files under
  `skills/<skill>/compiled/scripts/schemas/<n>.json`. The manifest records
  `scriptId`, `purpose`, `entrypoint`, package-relative `sourcePath`, `artifactPath`
  and the input/output closure. The Bundle still keeps the original shared
  resources; the Compiler does not execute Python or claim Host Script Runner
  semantics.

### Predicate Evidence guarantees

`assurance/predicates.yaml` `evidence.requires.<parameter>[]` entries must resolve to
exactly one `evidenceGuarantee` export of a dependency declared by the Skill. The
accepted author references are the exact exported guarantee ID, `alias::exportId`
and the CA-SL 1.6.0 §8.1 example form `alias.exportId`. Zero or multiple matches,
duplicate references, unknown owners and files absent from the pinned snapshot fail
closed.

The artifact records the checked link in `skills[].evidenceGuarantees[]`
(`predicateId`, `parameter`, original `guarantee`, `dependencyId`,
`stablePackageId`, `exportId`, `owner`, `sourcePath`) and only the actually consumed
exports in `dependencyClosure[].evidenceGuaranteeExports[]`. The descriptor file
content (Authority / Scope / Correlation / Freshness) is Publisher-owned; the
Compiler proves export identity, owner attribution, path and snapshot presence, not
the business semantics of the evidence.

### Request Schema lowering

The frozen `/2` artifact carries a proto2 input descriptor generated from the
validated local G.4 closure. The exact lowering rules are:

- `[T, "null"]` is the only admitted union and the order is strict; `[null, T]`
  and every other order/multiplicity fail closed. Missing or unsupported `type`
  never degrades to `string`.
- Optional scalar/message fields keep proto2 presence. An optional array is
  lowered to a presence wrapper message with one repeated `items` field, so
  absent, empty and non-empty remain distinguishable on the wire. Required
  arrays stay plain repeated fields.
- A nullable `[T, "null"]` field is a proto2 wrapper with oneof
  `state { T value = 1; bool is_null = 2; }`. Nullable array items get one such
  wrapper per element; nested arrays get a list message.
- Local G.4 `$ref` (exact `$id` or package-relative path) is expanded from the
  validated closure. `$ref` with assertion siblings, unsupported fragments,
  unresolved targets and cycles fail before an artifact is produced.
- Relative references are normalized as POSIX URI-references (`path.Clean`)
  against the referring file, and must stay inside the Skill package or the
  dependency snapshot. `../` moves to the parent directory; it is never removed
  textually. Scheme/authority/query/fragment, absolute paths and root escape are
  rejected by the same resolver used by the G.4 validator, CEL input builder and
  Context resolver.

A successful BuildResult keeps non-blocking warning diagnostics (for example an
unused resolved snapshot); only `severity=error` blocks output. A failed
BuildResult carries neither output files nor a dependency closure.

The diagnostic `code` is a stable UPPER_SNAKE_CASE string, not a closed
enumeration. New codes may be added additively within `/2`; consumers must
switch on the codes they handle and fail closed on unknown codes, never on a
hard-coded closed set. `PROVIDER-HANDOFF.md` §5 lists the codes a Publisher is
most likely to encounter, not the complete vocabulary.

### External OpenAPI 3.0 requestSchema root

A Skill-owned `requestSchema` entry is either a local G.4 root (validated as
above) or a **pure OpenAPI 3.0 root alias**. The alias file contains exactly one
`$ref` key and no sibling Schema keyword:

```yaml
# skills/<skill>/schemas/req.schema.yaml
$ref: tgpp-common::urn:example:3gpp:SmContextCreateData
```

The spelling is `<contract-dependency-alias>::<exact Schema export id>` and it is
normative for this contract family: CA-SL 1.6.0 leaves the wire spelling to the
Compiler Owner and this freeze fixes it. The
alias must be declared by the same `Contract.dependencies`, the snapshot must
export exactly that Schema id with `dialect: openapi-3.0`, and the export must
select an exact `#/components/schemas/<component>[/...]` JSON Pointer.
Path/response/parameter pointers are rejected. **The pointer is a deliberately
restricted RFC 6901 subset: the `schemas` component token and every deeper
token must be non-empty.** RFC 6901 itself permits an empty property-name token
(a trailing `/`, a `//`, or an empty component); `/2` does not, so a Schema
property whose name is the empty string cannot be selected. The same grammar is
enforced by the JSON Schema pattern, the Compiler link pass
(`ValidOAS3SchemaPointer`) and the Runtime validator, so the three layers never
diverge. Pointer tokens must use valid RFC 6901 escapes (`~0` and `~1`; `~2` or
a trailing `~` is rejected). An OAS3 location or resource must never carry a
`schemaId` key, not even an empty one: the key's presence is rejected at decode
and by the manifest validator.

The presence scan is case-insensitive and rejects case-insensitive duplicate
JSON keys, because Go struct decoding matches field names case-insensitively.
Duplicate detection uses Unicode Simple Case Folding (`strings.EqualFold`
semantics, so `requeſtSchema` and `requestSchema` collide; U+017F LONG S is the
canonical example). Every `/2` decoder shares one closed canonical view: it
rejects JSON `null` anywhere, trailing JSON values, unknown fields and
case-insensitive duplicate object members before returning a DTO. The JSON
Schema describes the canonical wire form (lowercase field names); a decoder
matches field names case-insensitively as a Go decoding property, so a
non-canonical-cased key is not canonical wire output even when a decoder accepts
it, and the duplicate fold rejection guarantees the typed view never diverges
from the raw bytes. Execution order in the Compiler is: (1) raw-byte
`null`/duplicate rejection, (2) typed struct decode, (3) raw-token OAS3
`schemaId` presence scan, (4) required-field checks, then the decoded manifest is
returned. The Runtime order is: (1) forbidden digest-key scan, (2) raw-byte
`null`/duplicate rejection and typed decode, (3) OAS3 presence scan,
(4) required-field checks. The presence scan re-reads the original bytes and
fails closed before any manifest is returned. Malformed aliases,
undeclared aliases, unknown export ids, non-OAS3 targets, dangling pointers,
duplicate pinned aliases, references that escape or are absent from
`manifest.files[]`, and reference cycles all fail closed with no artifact.

The Compiler validates only the reachable OAS 3.0 Schema Object closure with OAS
3.0 semantics (`nullable`, `allOf`/`anyOf`/`oneOf`, `discriminator`, …);
JSON-Schema-2020-only keywords (`$id`, `if`, `patternProperties`, …) are rejected
instead of being projected. The original bytes are never copied, rewritten or
normalized. The OAS3 root and every reachable Schema export are recorded in
`requestSchema.rootLocation` / `requestSchema.resources[]` as
`dependencyId + sourceFile + pointer` with `dialect: openapi-3.0`, and enter
`dependencyClosure[].schemaExports[]`. The OAS3 root location carries no
`schemaId` key at all (its presence, even empty, is rejected); the resources
array is the complete pinned closure including the
root location itself, must be non-empty for an OAS3 root, must contain only
`openapi-3.0` resources (never a mixed dialect), and is unique by
`dependencyId + sourceFile + pointer`. Resource order has no business meaning;
the Compiler emits it deterministically (Schema export id order). A G.4 root
keeps its root in `rootLocation.artifactPath`; G.4 `resources[]` are local
compiled files and may legitimately be empty.

`when` typing for an external OAS3 root is supported for both forms. The event-only
form uses the event environment. A `when` that reads `input` is typed by analysing
the pinned OAS 3.0 Schema Object closure with the same presence model as the local
G.4 path (SR-013 07d): `anyOf` / `oneOf` expose a field only when every branch
declares it with the same lowerable type (unconditional only when every branch
requires it), `allOf` combines by intersection, `nullable: true` keeps the EC02
three-state wrapper, optional fields need a `has()` guard, and a field whose type
conflicts across branches fails closed. Property names must be CEL field
identifiers and must not be CEL reserved words (`true`, `null`, `in`, …); both are
rejected at link time instead of failing later in the CEL type check. The Compiler
still never copies, rewrites or projects the pinned document; the typing exists
only in the generated descriptor. Such an Artifact lists
`ca-sl-1.6.0.oas3-when-input-typing` in `validationScope.validatedPasses[]`.

The snapshot-less `Check` pass cannot type an external `input` reference, so it
reports that boundary explicitly; Build and the snapshot-aware `CheckRequest` entry
(the `skillc2 check` CLI and the `skillc2Check` WASM function) run the link pass
with the resolved snapshots and type the expression exactly as Build does. A typing
failure fails the Build closed: no Artifact is emitted with an approximated input
type.

Runtime recovery is symmetric: given only the Artifact bytes plus the pinned
snapshots, `RecoverRequestSchemaRoots` re-checks the dependency identity tuple,
the export source file/pointer/dialect, and returns the root node decoded from the
pinned snapshot.

## Artifact layout

The layout is the frozen candidate from SR-013 §5.2 / EC02 §5.2:

```text
manifest.json
skills/<skill-name>/compiled/procedure.json
skills/<skill-name>/compiled/ingress-links.json
skills/<skill-name>/compiled/request-schema/descriptor.json
skills/<skill-name>/compiled/request-schema/g4/root.json
skills/<skill-name>/compiled/request-schema/g4/resources/<resource>.json
skills/<skill-name>/compiled/scripts/<scriptId>.py
skills/<skill-name>/compiled/scripts/schemas/<n>.json
skills/<skill-name>/compiled/when.checked.pb
skills/<skill-name>/compiled/when.types.pb
```

`when.*.pb` exists only for a Skill that declares `when`. Local G.4 roots and their
local `$ref` closure are normalized into artifact files. An external OAS3 root is a
single-`$ref` alias and is represented in the manifest by dependency identity, source
file and JSON Pointer; the original YAML is never copied, projected or listed as a
Compiler output file. `request-schema/g4/**` files exist only for a G.4 root.
`when.requestSchemaRef` / `when.resolvedRequestSchemaLocation` are emitted only for an
input-typed `when`; an event-only `when` never claims an input Schema location, even
when the Skill declares a `requestSchema`. When an input-typed `when` does carry
`resolvedRequestSchemaLocation`, Runtime requires it to be exactly equal to
`requestSchema.rootLocation` (dialect-appropriate fields); a missing location, a
differing location, or a location without a `requestSchemaRef` fails admission.

A Skill that declares `Contract.contexts` records the checked mapping in
`skills[].contextBindings[]` (`name`, `dependencyId`, `stablePackageId`, `schemaId`,
`dialect`, `schemaPath`, optional `pointer`). The `pointer` may be omitted or an
explicit empty string; both mean the whole exported file root, and the JSON
Schema accepts the explicit empty string. A Context name is unique inside one
Skill and is the only uniqueness constraint; the same Schema export may appear in
more than one binding. The Compiler projects the exact export `pointer` into the
binding (absent/empty means the whole exported file root) and Runtime requires the
binding pointer to equal the pinned export pointer exactly. Runtime resolves
`context.<name>` through that binding to the exact Schema export listed in
`dependencyClosure[].schemaExports[]`; it never guesses the mapping from a name.

A Skill that references Scripts records `skills[].scripts[]` and emits the exact
referenced Script source plus its canonical G.4 input/output Schema closure. Script
entries carry no digest and only the referenced registry entries are emitted.

A Skill that consumes Predicate Evidence guarantees records
`skills[].evidenceGuarantees[]`; the consumed export appears once in
`dependencyClosure[].evidenceGuaranteeExports[]` with its declared owner and
snapshot-relative `sourcePath`.

`scripts[]`, `evidenceGuarantees[]` and `evidenceGuaranteeExports[]` are additive
candidates for independent review, not part of an already frozen EC02 / SR-013
field list. They change the artifact shape only in an additive way, still with no
digest or signature.

## Open decisions for independent review

Gate A independent review (2026-12-02) resolved the A-group semantics applied
here: optional Context pointer follows the Schema export pointer; Context Schema
reuse across Context names is allowed; `contextBindings[]` stay
`dependencyId + stablePackageId + schemaId` without version/publisher; OAS3 root
has no `schemaId`; OAS3 resources are the complete closure including the root;
dialect-mixed resources are rejected; `resolvedRequestSchemaLocation` equals
`rootLocation` exactly. The B group (`scripts[]`, `evidenceGuarantees[]`) stays
additive and out of the current freeze.

These are explicitly recorded rather than silently assumed:

1. **`validationScope.status`.** The v1alpha5 manifest uses
   `FULL_LANGUAGE_VALIDATION`. This family uses `STATIC_LANGUAGE_VALIDATION` and
   requires a non-empty `notValidated[]` so the manifest can never imply runtime or
   product qualification. The name is confirmed for the freeze.
2. **OAS3 Source Bundle dependency kind.** Deliberately absent from the frozen
   surface until SR-031 publishes the Source Bundle. Adding it later is an additive
   schema change, not a compatibility path.
3. **Owner real-package consumption.** `owner-mas-1.6.0` is a real release, but the
   Compiler consumes Publisher-produced Interface Packages. Verifying the Owner
   22/22 binding therefore needs either a Publisher 1.6.0 Interface Package or a
   fixture explicitly derived from the real release and marked `TEST_FIXTURE_ONLY`.
   This is a cross-repo dependency on the Publisher, not on the Compiler's own work.
4. **`when.sourcePath`** is constrained to
   `skills/<skill>/assurance/contract.yaml`, matching the unique author location.
   Confirmed for the freeze.
5. **Golden ownership.** The 24 declared CA-SL goldens are not all Compiler-static:
   event-payload validation and `EXCLUDE_NO_FALLBACK` belong to the Host runtime.
   See the Next gate matrix record for the proposed split.
6. **Script artifact fields.** `skills[].scripts[]`, `script-source` /
   `script-schema` roles and the Script source/Schema closure paths are additive
   candidates needed by CA-SL 1.6.0 §14. They are not yet named by EC02 / SR-013.
   Freeze scope: their wire shape is frozen as additive extension fields, but the
   Script execution contract (Host Script Runner, process/capability model, error
   and receipt semantics) remains outside `/2` and is **not** claimed by this
   contract.
7. **Predicate Evidence guarantee fields.** `skills[].evidenceGuarantees[]` and
   `dependencyClosure[].evidenceGuaranteeExports[]` record the checked link, but
   the Evidence Descriptor business semantics remain Publisher-owned. Freeze scope:
   the wire shape and the accepted reference syntax (exact ID / `alias::exportId` /
   `alias.exportId`) are frozen as additive extension fields; Evidence business
   semantics and runtime evaluation remain outside `/2`.
8. **External requestSchema alias spelling.** CA-SL 1.6.0 §12.1 leaves the wire
   spelling of a Skill-owned requestSchema external reference to the Compiler Owner
   and the frozen Golden. This family uses `<alias>::<exportId>` (the same
   `alias::id` shape already used by `Contract.contexts`). The spelling is
   **normative for `/2`**; it is implemented, tested and within the freeze scope.
9. **OAS3 root `dependencyKind`.** The external root currently enters
   `dependencyClosure` as a Schema-only Interface Package
   (`kind=interface-package`, zero Callable exports). A dedicated Source Bundle
   dependency kind remains absent until SR-031 publishes the frozen wire fields
   (see decision 2).

The `/2` contract family is **FROZEN**. This is a contract freeze only;
downstream Provider 2.0.0 must still wait for the separately authorized
Compiler 3.0.0 and Provider release gates before treating it as a released
consumption contract.
