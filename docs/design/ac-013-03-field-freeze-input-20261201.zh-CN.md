# AC-013-03 字段冻结评审输入包（2026-12-01）

> 文档类型：**冻结评审输入材料**，不是设计批准、不是冻结决定、不改变任何 AC 状态。
> 状态：`GATE_A_REMEDIATED_PENDING_TARGETED_REREVIEW`（2026-12-02；整改 PR：Compiler #90 `e84ff4d`、ca-runtime #186 `980ecb2`）。Gate A 独立复核结论为 NEEDS_REVISION；本文件已按八项裁决更新，对应 JSON Schema / Compiler / Runtime / 测试整改已落地。冻结结论仍只能由总控/独立复评给出；本文件不构成自批准，B 组 `scripts[]`/`evidenceGuarantees[]` 仍为 additive、不纳入本轮冻结。
> 依据：`contracts/2`（`FREEZE_CANDIDATE`）、Compiler 3.0.0 实现（main `38b9fae`）、Runtime candidate consumer（`ca-runtime` main `93106dd`）、跨仓真实 CI 证据。
> 局部非目标：发布 Compiler 3.0.0 / 冻结 SR-013 / 把候选字段用于生产契约。

## 1. 目的与范围

AC-013-03 当前状态为"冻结候选"。本输入包把需要独立复评裁决的**字段集合、语义边界、已实现证据、开放问题**固定成可复核材料，避免冻结决策依赖分散的 PR 讨论。

范围仅限 Compiler `/2` Artifact Manifest 中的 additive candidate 字段与 external requestSchema 描述符；**不包含** Compiler/Publisher/Runtime 发布、Provider 2.0.0 验收或 Studio 迁移。

## 2. 建议本轮冻结（A 组）

这两组字段已有"Compiler 生成 + Runtime 复核"双侧实现与跨仓真实证据，冻结成本最低。

### 2.1 `skills[].contextBindings[]`

Schema（`contracts/2/artifact-manifest.schema.json#/$defs/contextBinding`）：

| 字段 | 形状 | 约束 |
|---|---|---|
| `name` | string | `^[A-Za-z_][A-Za-z0-9_]*$`；同一 Skill 内唯一 |
| `dependencyId` | string | `^[A-Za-z][A-Za-z0-9_-]*$`，必须是 `dependencyClosure` 的 alias |
| `stablePackageId` | string | URI scheme 前缀；必须与 closure 中该依赖一致 |
| `schemaId` | string | 1..512，必须是被依赖包导出的 `schema` export id |
| `dialect` | enum | `g4` \| `openapi-3.0`，必须与 export 一致 |
| `schemaPath` | posixPath | 包内文件路径，必须与 export 一致 |
| `pointer` | string? | `^(#\|#/.*)$` 可选；若出现必须与 export 一致 |

已实现证据：

- Compiler：`internal/sl16/binding.go`（`Link`）+ `assembleSkill` 生成；Artifact manifest 自校验 `ValidateArtifactManifest` 校验唯一 Schema 绑定/closure dialect/RFC6901 pointer；`tests/runtime` 覆盖重复 pinned alias / 重复 Context name / 重复 dependencyClosure fail-closed 与按 Skill 作用域。
- Runtime：`internal/deployment/compilerartifact/recover.go::RecoverContextBindings` 复核完整 identity tuple（alias + stablePackageId + version + publisher）→ export id/dialect/schemaPath/pointer → 从 pinned snapshot bytes 解码根；handoff fixture 端到端 3 个 g4 Context 恢复（`TestConsumeCompilerProducedArtifactHandoff`）。
- 跨仓：`tests/provider/TestCrossProducerAPIConsumptionLoop`、`TestRealPublisherInterfacePackage`、`TestRealSR031SchemaOnlyPackage`。

Gate A 复核结论（2026-12-02，已落地为本文冻结语义）：

1. `pointer` 可选；省略与显式空字符串等价，均表示导出的整个文件根；出现非空 pointer 时必须精确等于该 Schema export 的 pointer（G.4 常见无 pointer，OAS3 Context 同样跟随 export pointer，不强制必带）。JSON Schema、Compiler 与 Runtime 对 absent/empty 语义一致。OAS3 `requestSchema.rootLocation.pointer` / `resources[].pointer` 必须匹配 `#/components/schemas/<非空组件名>[/...]` 且转义合法。Context pointer 的 JSON Schema pattern 与 validator 对齐为允许 absent/empty 且拒绝非法 `~` 转义。
2. 不要求"同一 Schema export 只能绑定一个 Context name"：Context name 是值/上下文入口身份，不是 Schema 类型身份；`requester` 与 `recipient` 可以复用同一 Schema。仅要求同一 Skill 内 Context name 唯一。
3. binding 不增加 `version`/`publisher`：身份仍由 `dependencyId + stablePackageId + schemaId` 指向 closure 中的 Schema export，版本与 publisher 只来自 `dependencyClosure` 与 pinned snapshot。
4. 是：Runtime 按 Skill 作用域恢复（`skillName → contextName`），先拒绝重复 Skill name；Context name 只在单个 Skill 内唯一，不提升为全 Artifact 唯一。

### 2.2 `skills[].requestSchema` + `when.resolvedRequestSchemaLocation`

Schema（`contracts/2/artifact-manifest.schema.json#/$defs/requestSchema` 及 `g4Location`/`oas3Location`/`g4Resource`/`oas3Resource`）：

| 字段 | 形状 | 说明 |
|---|---|---|
| `sourceRef` | string | `^schemas/.+\.schema\.yaml$`，作者侧根声明 |
| `rootDialect` | enum | `g4` \| `openapi-3.0` |
| `rootLocation` | G4: `{artifactPath}`；OAS3: `{dependencyId, sourceFile, pointer}`（无 `schemaId`） | 二选一，字段集合互斥；OAS3 pointer 必填且必须 `#/components/schemas/...` |
| `resources[]` | G4: `{artifactPath}`；OAS3: `{dependencyId, sourceFile, pointer}` | 按 `rootDialect` 绑定：G.4 资源可空；OAS3 资源为完整 pinned 闭包（含 root）且非空；OAS3 资源必须能解析到 pinned snapshot |

已实现证据：

- Compiler #66：外部 OAS3 根别名 `<alias>::<exportId>`、OAS.3 闭包校验、07d CEL 输入类型推导；`tests/provider/TestRealSR031SchemaOnlyPackage`（真实 SR-031 bundle 本机 E2E，3GPP YAML 不入库）、`contracts/2/PROVIDER-HANDOFF.md` §8。
- Runtime：`RecoverRequestSchemas`（`recover_requestschema.go`）复核根/资源 identity、export、pointer 并从 pinned bytes 解码；handoff fixture 端到端（external openapi-3.0 根 + 1 resource）。
- 跨仓：Compiler CI 用 pinned ca-skills synthetic bridge 真实执行；SR-031 真实 3GPP bundle 本机 E2E PASS。

Gate A 复核结论（2026-12-02，已落地为本文冻结语义）：

1. OAS3 根不带 `schemaId`：wire 恒为 `dependencyId + sourceFile + pointer`；若未来要纳入 schema identity，必须同步修改 Schema、Compiler、Runtime 与 Golden，不能描述成"当前可选"。
2. `resources[]` 按集合语义：禁止重复（`dependencyId + sourceFile + pointer`）、顺序无业务语义，但 Compiler 必须确定性输出（当前按 export id 排序）；OAS3 为完整 pinned 闭包且包含 root 本身；"必须非空"只适用于 OAS3，G.4 root 已在 `artifactPath`，G.4 resources 可合法为空。OAS3 root/resource 的 pointer 统一冻结为 `#/components/schemas/<非空组件名>[/...]`，且每个 token 必须使用合法 RFC 6901 转义（`~0`/`~1`；`~2`、尾部 `~` 拒绝，`~01` 解码为字面量 `~1`）；任何 OAS3 location/resource **不得出现 `schemaId` 键（存在即拒绝，包括显式空字符串；大小写变体与大小写不敏感重复 key 同样拒绝）**，重复 key 检测使用 Unicode Simple Case Folding（`strings.EqualFold` 语义，`requeſtSchema`/`requestSchema` 视为重复）并在原始 JSON token 解析阶段完成，G.4 的可选 `schemaId` 保持不变。
3. 必须同 dialect：G.4 root 只能配 G.4 resources，OAS3 root 只能配 OAS3 resources；JSON Schema、Compiler manifest 校验与 Runtime 校验同时拒绝混用。
4. 是：`when.requestSchemaRef` 非空时，Runtime 与 Compiler manifest 校验都强制 `when.resolvedRequestSchemaLocation` 与 `requestSchema.rootLocation` 完全相等（按 dialect 对应字段）；没有 input 引用时不得携带 resolved location。

## 3. 建议继续保留 additive（B 组，暂不冻结）

这些字段需要 Owner / Host 运行时语义，Compiler 侧只能证明静态归属；提前冻结会把未定义语义写进正式契约。

| 字段 | 现有实现 | 冻结阻塞点 |
|---|---|---|
| `skills[].scripts[]`（`scriptBinding`：Script 引用/kind/entrypoint/purpose + `scriptSchema` 的 G.4 闭包 `resources[]`） | Compiler #65：`scripts/manifest.yaml` 解析/校验、`operation.script`→transform、Predicate `evaluator.script`→predicate 绑定、inputSchema 绑定、Artifact 投影 | Host 执行契约（进程/能力/Schema 校验时机）、错误与回执语义、Script 与 `when`/Evidence 的运行时边界未定义 |
| `skills[].evidenceGuarantees[]`（`evidenceGuaranteeBinding`：predicateId/parameter/guarantee/dependencyId/stablePackageId/exportId/owner/sourcePath） | Compiler #65：`evidence.requires` → 依赖声明唯一 `evidenceGuarantee` export 的 identity 归属链接 | Evidence Descriptor 业务语义归 Owner；Runtime 验证边界（是否消费 Descriptor、如何判定 freshness）未定义 |
| `dependencyClosure[].evidenceGuaranteeExports[]` | Compiler #65：只含实际消费的 guarantee export | 同上；与 Owner 发布契约的字段命名/冻结未定 |

## 4. 证据索引（可复核）

| 类别 | 位置 |
|---|---|
| 契约 | `ca-skill-compiler/contracts/2/{artifact-manifest,interface-package,build-request,build-result,dependency-inspection}.schema.json`、`README.md`、`PROVIDER-HANDOFF.md`、`contract-package.json`（status=FREEZE_CANDIDATE） |
| Compiler 实现 | `internal/api2/{types,codec}.go`、`internal/sl16/{binding,build,check,scripts,evidence_guarantee}.go`、`tests/runtime/`、`tests/provider/` |
| Runtime 实现 | `ca-runtime/internal/deployment/compilerartifact/{decode,validate,recover,recover_requestschema}.go` + tests、`testdata/compiler-artifact-handoff/` |
| 跨仓证据 | Compiler #65 `fe0aeb1`、#66 `0ddfc8b`、#68 `0edefe7`、#69 `8c71882`、#72 `a7c6a84`、#74 `863bf0a`、#75 `77f34ba`、#76 `0e2c9d8`、#78 `38b9fae`；Publisher #49 `a9d4fde` / #50 `b3314ad`；ca-skills #93 `7d257af` / #94 `3bfaa38`；Runtime #178 `0a880e7`、#179 `f613cbc`、#180 `dc82395`、#181 `960eba9`、#182 `2632122`、#183 `93106dd` |
| CI 证据 | Compiler：跨生产者 loop + handoff artifact 上传（run 46633494871 等）；Runtime：`consumer-gate`（linux/windows）+ `handoff-drift`（`RUNTIME_HANDOFF_FIXTURE_MATCHES_COMPILER_OUTPUT`） |

## 5. 冻结完成判定（建议）

A 组冻结需要同时满足：

1. Gate A 八项结论已落地（本文件 §2 与 Schema/Compiler/Runtime/测试已同步），且定向复核对最终 Head 给出 APPROVE_FOR_READY（当前为待定向复核，不得跳过）；
2. `contracts/2` 的 `contract-package.json` 状态由 `FREEZE_CANDIDATE` 更新为冻结状态，且 schema `$id`/版本策略明确（是否需要新的契约版本号）；
3. Runtime consumer 与 Compiler 生成端在同一契约版本上重跑测试（含 handoff drift guard）；
4. 冻结记录写入 Next SR-013 §2/§5.5 与本证据矩阵；
5. 冻结后才授权启动 Runtime `ArtifactResolver`/RuntimeHost 的 `/2` 接线。

## 6. 明确不声称

- 不声称 AC-013-03 已冻结或 PASS；
- 不声称 Compiler 3.0.0/Publisher/Provider/SR-031 已发布；
- 不把本文件当作独立复评结论；
- 不把候选字段用于生产契约。
