# Provider 2.0.0 hand-off: the Compiler `/2` Interface Package contract

> Status: **FROZEN (contract only)**. This is not a Compiler 3.0.0 release,
> Publisher release, or downstream product qualification. Do not cite this page
> as a published consumption agreement until the separately authorized Compiler
> 3.0.0 and Publisher release gates complete.

This page is the consumption guide for the only machine contract a Provider /
Publisher needs in order to produce something Compiler 3.0.0 accepts:
`connectionagent.io/interface-package/2`. The authoritative definition is
[`interface-package.schema.json`](interface-package.schema.json); this page only
explains the rules the schema alone cannot express.

## 1. Who produces, who consumes

| Step | Owner | Artifact |
|---|---|---|
| Provider / MAS Owner publishes its own catalogue | Provider / Owner repo | Owner-specific `/2` DTOs (Owner identity, not Compiler identity) |
| Publisher turns that into an Interface Package | `ca-client-tools` Publisher | `connectionagent.io/interface-package/2` manifest + files |
| Compiler consumes the pinned snapshot | `ca-skill-compiler` 3.0.0 | `Check` / `Build` / `Verify` over the `/2` contracts |

The Compiler never reads a Provider or Owner catalogue directly (EC02 §5.1.1).
The Provider-specific catalogue DTOs are **not** Compiler `/2` DTOs and must not
be reused as such.

## 2. Required manifest shape

```json
{
  "apiVersion": "connectionagent.io/interface-package/2",
  "packageId": "urn:<publisher>:<package>",
  "version": "<immutable version>",
  "languageTarget": "connectionagent.io/v1.6.0",
  "publisher": { "id": "urn:...", "kind": "<publisher kind>" },
  "dependencies": [],
  "exports": [],
  "files": [{ "path": "schemas/input.schema.json" }]
}
```

Every object is closed (`additionalProperties: false`): an undeclared field is
rejected, never ignored. `files[]` must list every file the package ships that a
consumer may reference; a schema export whose `path` is not listed is rejected,
and every listed file must actually be present in the immutable snapshot the
caller supplies. The Compiler also rejects the inverse: a snapshot file that the
manifest does not declare is `DEPENDENCY_FILE_UNEXPECTED`, so a `$ref` can never
reach a file that a formal Package cannot reproduce.

Identity is the exact tuple
`(dependencyId, stablePackageId, version, publisher.id, publisher.kind, languageTarget)`.
The manifest's `packageId`, `version` and `publisher` must equal the snapshot
identity in `BuildRequest.resolvedDependencies[]`; a match on only package id and
version is not enough.

## 3. Export kinds

| `kind` | Required fields | Compiler rule |
|---|---|---|
| `capability` | `id`, `owner`, `callables` | exactly one Callable membership; zero or multiple is rejected |
| `callable` | `id`, `owner`, `callableKind`, `effect`, `inputSchemaRef`, `outputSchemaRef` | `callableKind` is `operation` or `observation`; `observation` must be `READ` |
| `schema` | `id`, `owner`, `dialect`, `path` | `dialect` is `g4` or `openapi-3.0`; `path` must be declared in `files[]` |
| `evidenceGuarantee` | `id`, `owner`, `path` | file must be declared in `files[]` (`EXPORT_INVALID` otherwise) |

A **Schema-only** package is legal: zero `capability` and zero `callable`
exports, only `schema` exports. It must contain at least one `schema` export and
must not contain an `evidenceGuarantee` export; an empty package, an
evidence-only package and a schema+evidence package are rejected. It creates no
Capability grant, no Callable binding and no Tool allowlist, but its Schema
exports still enter the dependency closure when a Skill references them. A
Schema export may select a sub-Schema with an RFC 6901 `pointer`; the selected
root's `$id`, when present, must equal the manifest export `id`, and a missing
root `$id` is allowed because the manifest export `id` is the identity. A
Schema-only Host Context package is consumed only through `Contract.contexts`:

```yaml
dependencies:
  host-context: urn:connectionagent:ca:host-context
contexts:
  subject: host-context::urn:connectionagent:ca:context:subject:v1
```

The alias must be declared, the Schema id must be exported by that package, the
same Schema may not be declared twice, and each `Procedure.inputs` value must be
an exact `context.<name>[.<path>]` present in the exported Schema. No validator
ever requires a Host Context package to export a Capability.

An `evidenceGuarantee` export is consumed only when a Skill Predicate declares it
in `evidence.requires`; it does not create a Capability grant or Callable binding
and it is never part of a Schema-only package. The export must be declared by a
package that also has a Capability / Schema surface, `path` must be listed in
`files[]` and present in the pinned snapshot, and the same guarantee ID must be
resolvable to exactly one declared dependency. The Compiler records the checked
link and the declared `owner`; the descriptor file's Authority / Scope /
Correlation / Freshness semantics remain the Publisher's responsibility and are
not validated as business evidence by the Compiler.

A Schema-only package may also back a Skill-owned `requestSchema` **external
OpenAPI 3.0 root**: the Skill entry file is a single `$ref` alias
`<declared-alias>::<export-id>` with no sibling Schema keyword, and the export
must be `dialect: openapi-3.0` with an exact `#/components/schemas/...` pointer.
The pointer is a restricted RFC 6901 subset: every token (the component name and
each deeper token) must be non-empty, so RFC 6901 empty property-name tokens are
rejected by the Schema pattern, the Compiler and the Runtime alike.
The package must therefore publish the original OAS3 file in `files[]`, export
every Component the selected root can reach, and keep each export pointer exact.
The Compiler validates the reachable OAS 3.0 Schema Object closure and records the
pinned `dependencyId + sourceFile + pointer` in the Artifact; it never copies or
rewrites the OAS3 document. Relevant fail-closed codes: `SCHEMA_INVALID`
(malformed alias, non-OAS3 target, dangling pointer, unsupported OAS3 keyword,
reference cycle or escape), `SCHEMA_MISSING` (undeclared alias or unknown export
id), `DEPENDENCY_SNAPSHOT_MISSING`, and `DEPENDENCY_FILE_MISSING` /
`DEPENDENCY_FILE_UNEXPECTED` for the snapshot file closure.

## 4. No digest, no signature

The contract defines **no** `sha256`, `sourceDigest`, `dependencyDigest`,
`packageDigest`, checksum, signature or trust registry. Exact dependency
identity is the logical tuple

```text
(dependencyId, stablePackageId, version, publisher.id, publisher.kind, languageTarget)
```

plus the immutable snapshot bytes the caller supplies in
`BuildRequest.resolvedDependencies[].files[]`. A Publisher must not invent a
digest field to "prove" identity: it would be rejected as an unknown field.

## 5. How the Compiler proves conformance

The Publisher does not need a special Compiler mode. Declare the package as a
resolved dependency and run `Check` (or `Build`):

```json
{
  "apiVersion": "connectionagent.io/compiler-build-request/2",
  "languageTarget": "connectionagent.io/v1.6.0",
  "files": [ ... ],
  "resolvedDependencies": [{
    "dependencyId": "mas",
    "kind": "interface-package",
    "stablePackageId": "urn:openamsm:mas:tool-contracts",
    "version": "1.6.0",
    "publisher": { "id": "urn:openamsm:mas:tool-contracts", "kind": "owner" },
    "languageTarget": "connectionagent.io/v1.6.0",
    "interfacePackagePath": "manifest.json",
    "files": [{ "path": "manifest.json", "bytes": "<base64>" }]
  }]
}
```

A package is consumable exactly when `Check` returns no diagnostics and `Build`
produces an artifact. Diagnostic `code` values are stable strings but the
vocabulary is not closed by the JSON Schema: new codes may be added additively,
and this table lists the codes a Publisher is most likely to encounter, not the
complete set. Relevant fail-closed codes:

| Code | Meaning |
|---|---|
| `API_VERSION_MISMATCH` | not `connectionagent.io/interface-package/2` |
| `LANGUAGE_TARGET_MISMATCH` | not `connectionagent.io/v1.6.0` |
| `PACKAGE_IDENTITY_INVALID` | `packageId`, `version` or publisher id/kind invalid |
| `DEPENDENCY_DUPLICATE` / `DEPENDENCY_SNAPSHOT_MISSING` | dependency edges inconsistent with the declared snapshot |
| `DEPENDENCY_ID_MISMATCH` | manifest `packageId`/`version` disagree with the resolved snapshot |
| `DEPENDENCY_PUBLISHER_MISMATCH` | manifest publisher disagrees with the resolved snapshot publisher |
| `DEPENDENCY_LANGUAGE_TARGET_MISMATCH` | manifest `languageTarget` is not `connectionagent.io/v1.6.0` |
| `DEPENDENCY_FILE_MISSING` | a manifest `files[].path` is absent from the snapshot bytes |
| `CONTEXT_SCHEMA_UNDECLARED` | a Context references an undeclared dependency alias |
| `CONTEXT_SCHEMA_MISMATCH` | Context Schema id, duplicate declaration or export shape invalid |
| `SOURCE_PATH_INVALID` | `Procedure.inputs` is not an exact declared `context.*` path |
| `CAPABILITY_CALLABLE_CARDINALITY_INVALID` | a Capability does not have exactly one Callable |
| `CALLABLE_CAPABILITY_CARDINALITY_INVALID` | a Callable is not claimed by exactly one Capability |
| `CAPABILITY_UNRESOLVED` | a Capability names a Callable the package does not export |
| `CAPABILITY_SCHEMA_MISMATCH` | input/output Schema references disagree across exports |
| `EXPORT_SCHEMA_FILE_MISSING` | a Schema export path is not declared in `files[]` |
| `EXPORT_INVALID` / `EXPORT_DUPLICATE` / `DUPLICATE_PATH` | export shape or membership invalid |
| `SCHEMA_INVALID` | Schema export or external OAS3 reference shape/keyword/pointer/cycle invalid |
| `SCHEMA_MISSING` | an external Schema reference names an undeclared alias or unknown export id |
| `PATH_INVALID` | non-POSIX or escaping path |

## 6. What this contract does not cover yet

- **OAS3 Source Bundle dependencies.** The `openapi-3.0` dialect is expressible
  for Schema exports, and a Skill `requestSchema` may reference such an export
  through an alias (see §3). A dedicated external Source Bundle dependency
  `kind` and its wire fields remain absent until SR-031 publishes and freezes
  them; Compiler `/2` currently rejects any dependency `kind` other than
  `interface-package`, and a 3GPP Common package must be delivered as a
  Schema-only Interface Package for now.
- **Provider release acceptance.** A package that passes `Check` is consumable,
  not "Provider 2.0.0 accepted". G0-06 stays MISSING until the Provider release
  exists and Compiler 3.0.0 consumes the real package.
- **Digests, signatures and trust.** Deliberately absent; see §4.

## 7. Machine-readable identity of this contract family

[`contract-package.json`](contract-package.json) lists the five `/2` contracts,
their `apiVersion` and schema `$id`, the `languageTarget` and the
`FREEZE_CANDIDATE` status. `internal/api2/contract_package_test.go` fails if the
index, the schemas or the Go constants disagree, or if a digest field appears.

## 8. Migrating an existing `interface-package/v1alpha1` Publisher to `/2`

This appendix records the **exact delta** a Publisher must implement to emit
`connectionagent.io/interface-package/2`. It is derived from the frozen `/2`
contract files in this directory and from the current Publisher output. The
Compiler adds **no compatibility path**: a `/1`-era package is rejected at
admission, so the Publisher must emit `/2` natively rather than translate at
consume time.

### 8.1 Current v1alpha1 output (observed)

The `ca-client-tools` `provider-2.0.0-rc.1` staged package is still:

```json
{
  "apiVersion": "connectionagent.io/interface-package/v1alpha1",
  "packageId": "urn:wtlab:ca-client-tools:openamsm-sbi-interface",
  "version": "2.0.0-rc.1",
  "languageTarget": "connectionagent.io/v1alpha5",
  "publisher": "ca-client-tools",
  "dependencies": [],
  "exports": [
    {"kind": "CallableCatalog", "id": "...", "path": "tool-catalog.yaml"},
    {"kind": "CapabilityCatalog", "id": "...", "path": "capabilities.json"},
    {"kind": "Schema", "id": "urn:...", "path": "schemas/....json"}
  ],
  "files": [{"path": "capabilities.json", "sha256": "sha256:..."}]
}
```

`tool-catalog.yaml` is `connectionagent.io/toolcatalog/v1alpha4`, the capability
catalog is `capabilities.json` (`{capabilities:[{id,members:[{callableId}]}]}`),
and the package itself carries a `TEST_FIXTURE_ONLY` marker stating that the
Compiler `/2` Interface Package contract is not published. Compiler `/2` rejects
this shape on every axis below.

### 8.2 Required wire changes

| v1alpha1 | `/2` | Notes |
|---|---|---|
| `apiVersion: connectionagent.io/interface-package/v1alpha1` | `connectionagent.io/interface-package/2` | exact string; any old value is `API_VERSION_MISMATCH` |
| `languageTarget: connectionagent.io/v1alpha5` | `connectionagent.io/v1.6.0` | exact string; no v1alpha5 target exists |
| `publisher: "<name>"` | `publisher: {"id": "urn:...", "kind": "owner\|provider\|host-context\|3gpp-common"}` | both fields required and validated |
| `dependencies: []` | `dependencies: [{"alias": "...", "packageId": "urn:...", "version": "..."}]` | alias is the Skill-side dependency name |
| `exports[].kind: "CallableCatalog"` | split into `capability` + `callable` exports | a catalog file is not an export identity in `/2` |
| `exports[].kind: "CapabilityCatalog"` | `capability` exports with exactly one Callable membership | membership is the Callable export ID list |
| `exports[].kind: "Schema"` | `schema` export with `{id, owner, dialect, path, pointer?}` | `dialect` is `g4` or `openapi-3.0`; `path` must be declared in `files[]`; `pointer` is an RFC 6901 fragment when the export selects a sub-Schema |
| `files[].sha256` | `files[].path` only | `/2` defines no digest; an unknown field is rejected |
| catalog `$ref`-style Schema references | exact Schema export `id`s in `inputSchemaRef` / `outputSchemaRef` | resolver uses export identity, not catalog paths |
| Capability -> member list from `capabilities.json` | one `capability` export per Skill-facing Capability with `callables: [<callableId>]` | exactly one Callable per Capability, and each Callable claimed by exactly one Capability (`CAPABILITY_CALLABLE_CARDINALITY_INVALID` / `CALLABLE_CAPABILITY_CARDINALITY_INVALID`) |
| ToolCatalog `kind: operation\|observation` | `callable.callableKind: operation\|observation` | `callable.effect` is `READ` or `MUTATION`; an observation must be `READ` |
| capability contract `scopePolicyRef` | `callable.scopePolicyRef` (optional, max 512) | carry the existing value unchanged; the Compiler consumes the identity, it does not evaluate the scope policy |
| ToolCatalog `ownerOutcomes` | no `/2` field | `additionalProperties: false` rejects it; Runtime outcome handling comes from the Callable's closed Input/Output Schema, not from an export field |
| — | `evidenceGuarantee` export `{id, owner, path}` | optional; required only when a Predicate `evidence.requires` link targets it. Not allowed in a Schema-only package |

`owner` values are the contract authority (for example `urn:openamsm:smf:mas`),
not the Publisher name. Every `id` is a stable identity chosen by the Publisher
and never a catalog file path. A Capability export and its single member Callable
export must name the same authority; the Compiler records the Callable owner in
`capabilityBindings[]`.

### 8.3 Schema-only package (`/2` shape)

The Host Context / 3GPP Common role is expressible only as a Schema-only `/2`
package: at least one `schema` export, **zero** `capability` and `callable`
exports, and no `evidenceGuarantee` export. It creates no Capability grant,
Callable binding or Tool allowlist. A Schema-only package may back a Skill
`Contract.contexts` entry, and (when the export is `openapi-3.0`) a Skill-owned
`requestSchema` external root alias.

### 8.4 Publisher self-check before hand-off

1. Emit the manifest with the fields above under `additionalProperties: false`
   semantics (no `sha256`, `digest`, `signature` or `trust` field anywhere).
2. List every shipped file in `files[]`; the consumer rejects an undeclared
   snapshot file (`DEPENDENCY_FILE_UNEXPECTED`) and a declared-but-missing file
   (`DEPENDENCY_FILE_MISSING`).
3. Make Capability/Callable membership bidirectional and unique, and resolve
   every Callable `inputSchemaRef` / `outputSchemaRef` to a Schema export.
4. Pin the package identity tuple `(packageId, version, publisher.id,
   publisher.kind, languageTarget)`; the Compiler compares the full tuple and
   nothing weaker.
5. Run the Compiler as a consumer before publishing:

   ```text
   skillc2 inspect --request build-request.json   # dependency projection check
   skillc2 check   --request build-request.json   # static admission
   skillc2 build   --request build-request.json --out artifact/
   ```

   with the package supplied in `resolvedDependencies[].files[]`.

### 8.5 What this appendix is not

- It does not change the frozen `/2` contract, the CA-SL 1.6.0 language
  contract, or any Artifact field.
- It is not Provider 2.0.0 acceptance: a package that passes `Check` is
  consumable, not qualified. G0-06 remains MISSING until the Provider release
  exists and Compiler 3.0.0 consumes the real package.
- It adds no Compiler-side compatibility path for `v1alpha1` or
  `Development/v1alpha1`; those remain rejected.
