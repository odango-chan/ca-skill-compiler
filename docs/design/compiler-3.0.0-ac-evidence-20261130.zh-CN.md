# Compiler 3.0.0 / API `/2` — AC 证据矩阵与移交快照

> 文档类型：实施证据矩阵（非设计权威、非发布声明）
> 状态：**READY_FOR_INDEPENDENT_REVIEW**；不改变 SR-013 / SR-029 状态，不构成 APPROVE，不表示已发布。
> 创建日期：2026-11-30
> 全局评审范围：继承根目录 Agent.md 的 review_scope
> 本文局部非目标：发布 Compiler 3.0.0、修改 SR 状态、把 NOT_RUN / BLOCKED 写成 PASS。

## 1. 固定快照

| 项目 | 固定值 |
|---|---|
| 设计基线 | `ca-agent-next@a309537630c7c481208771147c3ea2a318144592` |
| Compiler Base | `255ab85fa5abb4b0bf36656bf64250cafebf45cb` |
| 移交 Head | `e52f60f2745b721b60da33c501ed2ee9d27b6b11` |
| 整改前代码 Head | `044bbb05d3516900b87ec61375e2e2a9244c8a1e` |
| 本轮整改代码 Head（CI 已执行） | `45b0d702b3da3477e475e72d7bf1eac8258751dd` |
| 实施分支 | `feat/compiler-api2-contracts-20261130` |
| 实施 PR | [Compiler #63](https://github.com/odango-chan/ca-skill-compiler/pull/63)（Draft；最终 Head 由 PR 字段固定） |
| 门禁分析 PR | [Next #169](https://github.com/odango-chan/ca-agent-next/pull/169)（Draft） |
| 追踪 Issue | #62（OPEN；未创建重复主追踪 Issue） |
| CA-SL 正式输入 | `ca-sl-1.6.0` → `ce6301fd83f7e214044c7c13c3dcc400a6ec0b95` |
| Owner 正式输入 | `owner-mas-1.6.0` → `989e064cc02d4851d1e334a226bbcfd37524d5a3` |
| Provider | 最新仍 `v1.2.0`；G0-06 MISSING |
| SR-031 Source Bundle | DRAFT，未发布；AC-013-07 BLOCKED |

### 1.1 CI 运行记录（本轮实测，非推断）

| 工作流 | Run | Head | 结论 | 实际执行的步骤 |
|---|---|---|---|---|
| Compiler 3.0.0 official input gates | [46380508488](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508488) | `45b0d70` | success | 官方资产 + 24 Golden + 提交报告 `cmp` + Python 互操作（event/input 3 例、nullable 9 例、**optional array 6 例**）；Owner 步骤 skipped（NOT_RUN） |
| CA Skill Compiler integration acceptance | [46380508704](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508704) | `45b0d70` | success | 全量 Go 测试、vet、Native/WASM、CLI E2E、v1alpha5 Chromium parity、API2 Chromium Worker parity（7 文件逐字节一致，`outputFiles=6`） |
| Documentation integrity | [46380508507](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508507) | `45b0d70` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（前一次整改） | [46379791054](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46379791054) | `23f6211` | success | 官方资产 + 24 Golden + 提交报告 `cmp` + Python 互操作（含 optional array 6 例） |
| CA Skill Compiler integration acceptance（前一次整改） | [46379791184](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46379791184) | `23f6211` | success | 全量 Go 测试、vet、Native/WASM、CLI E2E、v1alpha5 + API2 Chromium parity |
| Compiler 3.0.0 official input gates（整改前） | [46373975454](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46373975454) | `044bbb0` | success | 官方资产 + 24 Golden + 报告比对 + Python 互操作 + nullable 三态 9 次求值 |
| CA Skill Compiler integration acceptance（整改前） | [46373975008](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46373975008) | `044bbb0` | success | 全量 Go 测试、vet、Native/WASM 构建、CLI E2E、v1alpha5 + API2 Chromium parity（7 文件逐字节一致，含 nullable when protos） |

`env-openamsm` 为私有仓库，官方 Owner 资产无法匿名下载。工作流因此在 `OWNER_RELEASE_TOKEN` 未配置时发布显式 NOT_RUN notice，并把 Owner 消费步骤标为 skipped，**不**把它写成 PASS。

## 2. `/2` 机器契约（AC-013-03）

| 契约 | API 身份 | Schema |
|---|---|---|
| BuildRequest | `connectionagent.io/compiler-build-request/2` | [`contracts/2/build-request.schema.json`](../../contracts/2/build-request.schema.json) |
| BuildResult | `connectionagent.io/compiler-build-result/2` | [`contracts/2/build-result.schema.json`](../../contracts/2/build-result.schema.json) |
| DependencyInspection | `connectionagent.io/compiler-dependency-inspection/2` | [`contracts/2/dependency-inspection.schema.json`](../../contracts/2/dependency-inspection.schema.json) |
| Runtime Artifact | `connectionagent.io/compiler-artifact/2` | [`contracts/2/artifact-manifest.schema.json`](../../contracts/2/artifact-manifest.schema.json) |
| Interface Package | `connectionagent.io/interface-package/2` | [`contracts/2/interface-package.schema.json`](../../contracts/2/interface-package.schema.json) |

`languageTarget=connectionagent.io/v1.6.0`；Compiler 版本 `3.0.0`；全部对象 `additionalProperties:false`；无 `sha256`/`digest`/签名；旧 v1alpha5 请求 fail-closed。Go DTO 与严格解码在 `internal/api2`；契约形状测试 14/14；DTO↔Schema 回环测试通过。`DependencyInspection /2` 已由 [`internal/sl16/inspect.go`](../../internal/sl16/inspect.go) 产生，并接入 `skillc2 inspect`；它区分 capability roots 与 schema-only closure。

Provider 2.0.0 交付面：[`contracts/2/contract-package.json`](../../contracts/2/contract-package.json) 以机器可读清单列出五份契约的 `apiVersion`、`$id`、`languageTarget` 与 `FREEZE_CANDIDATE` 状态；[`contracts/2/PROVIDER-HANDOFF.md`](../../contracts/2/PROVIDER-HANDOFF.md) 说明 Publisher 必须产出什么、Compiler 会拒绝什么（含逐项诊断码）。[`internal/api2/contract_package_test.go`](../../internal/api2/contract_package_test.go) 对该清单、Schema `$id`、Go 常量与"无摘要机制"做 fail-closed 校验。

**状态：冻结候选（freeze candidate）**。正式冻结仍待独立复评。

## 3. 逐 AC 状态

| AC | 状态 | 证据 | 未满足项 |
|---|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性，不重跑） | Next 固定归档 `39ccb00…`；Issue #102 | — |
| AC-013-02 | **PASS（语言本地 1.6.0 范围）** | `internal/sl16`：Contract/Procedure/Predicates 解析；event-only 与 input-typed `when`；标准 CheckedExpr/DescriptorSet；G.4 校验与闭包；SourcePath；nullable `[T,"null"]` 三态 lowering；**严格 `[T,"null"]` 顺序**；optional array presence wrapper（Missing/Empty/NonEmpty 三态）；nullable array item wrapper；嵌套数组；本地 `$ref` 展开与循环/兄弟关键字拒绝；24 项 Golden 已在 CI 从官方资产实际执行 | 外部 OAS3 子例归 AC-013-07；本行不是独立 APPROVE |
| AC-013-03 | **冻结候选** | `contracts/2` 五份 Schema；`internal/api2` DTO/解码/校验；14/14 形状用例；Interface Package 身份完整性（packageId/version/publisher/languageTarget + manifest `files[]` 实际存在）；orphan Callable 拒绝 | 正式冻结需独立复评；下游 Provider 不得当作正式消费契约 |
| AC-013-04 | **PARTIAL** | `internal/sl16/build.go` Build/Verify；两次构建字节一致；篡改/缺文件/旧版本拒绝；`cmd/skillc2` CLI E2E；WASM 构建；API2 真实 Chromium Worker parity（run 46380508704，7 文件含 nullable 与 optional array protos）；Go→Python optional-array 三态 6/6（run 46380508488） | OAS3 用例 BLOCKED；真实 Provider Package BLOCKED |
| AC-013-05 | BLOCKED | — | 前置未全 + 无发布授权 |
| AC-013-06 | **PARTIAL（实现已覆盖）/ BLOCKED（正式输入）** | Schema-only 依赖不生成 binding；零 Capability roots 合法；`Contract.contexts` → 精确 Schema export → 完整 `$ref` 闭包 → Procedure.inputs SourcePath 全链路绑定；未声明 alias / 未知 Schema id / 重复声明 / 不可解析路径均 fail-closed；Schema-only 包不要求 Capability export；closure 只含实际引用的 Callable / Schema exports | SR-030 正式 Host Context Package 未发布，正式正例仍为 TEST_FIXTURE_ONLY |
| AC-013-07 | BLOCKED / NOT_RUN | 外部 OAS3 在本地 G.4 路径显式 fail-closed | SR-031 Source Bundle 未发布 |
| AC-029-03/06/07 | PASS（实施范围） | 双向一对一 + orphan Callable 拒绝；**每个 Procedure 使用点都做阶段 kind 校验**（同一 Capability 的 operation/observation 复用不再被去重跳过）；最终 binding 按 Capability 去重；1.6.0-only 拒绝 | — |
| AC-029-05 | BLOCKED | 仅 TEST_FIXTURE_ONLY 算法验证 | Provider 2.0.0 / Codec READ |
| AC-029-10 | PASS（真实 Owner，TEST_FIXTURE_ONLY 派生） | `tests/owner`：22/22 binding、44 Schema exports、Verify 通过 | 正式 Publisher Interface Package 未发布 |

## 4. Golden 与互操作证据

- 24 项正式 Golden：[`tests/golden/report-20261130.json`](../../tests/golden/report-20261130.json)。CI 从官方 `ca-sl-1.6.0-language.zip` 解包执行，资产摘要 `282c088…` 校验通过，`release_provenance_test.go` 证明 vendored 文件与官方资产逐字节相同，且提交报告与新一次执行 `cmp` 逐字节一致（run 46380508488）。结果：**12 PASS** + 5 NOT_APPLICABLE_HOST + 7 BLOCKED_SR031（G0-013 已从 PASS_WITH_LIMITATION 升级为 PASS：nullable lowering 实现后仍按预期 `CEL_INVALID` 拒绝无守卫读取）。
- Go→Python：`tests/interop`。CI 使用 setup-python 3.14.6 + protobuf 7.36.2 + cel-expr-python 0.1.4，`Env.deserialize(Any)` 真实求值 3/3 一致（run 46380508488 步骤 10 **success**）。日志：`python interop: {"status": "PASS", "python": "3.14.6", "protobuf": "7.36.2", "typeUrl": "type.googleapis.com/cel.expr.CheckedExpr", ...}`。
- Nullable 三态 Go/Python：`tests/interop/verify_nullable.py` 在 Python 侧从 DescriptorSet 发现 wrapper（`connectionagent.ca.sl.v1.Input_1`），构造 Missing / Explicit Null / Concrete Value 三种输入，对 3 个程序 × 3 状态共 9 次求值全部一致。**CI 已执行**（run 46380508488）：`{"status": "PASS", ... "evaluations": 9}`。
- Optional array 三态 Go/Python：`tests/interop/verify_array.py` 从 DescriptorSet 发现 optional-array presence wrapper，构造 Missing / Empty / NonEmpty 三种输入，对 2 个程序 × 3 状态共 6 次求值全部一致。**CI 已执行**（run 46380508488）：`{"status": "PASS", ... "field": "optionalArray", "wrapper": "connectionagent.ca.sl.v1.Input_1", "evaluations": 6}`。
- Chromium Worker parity：`scripts/chromium-api2.mjs` 在真实 headless Chromium + WASM 下运行，7 个 artifact（含 nullable `when.checked.pb` / `when.types.pb` 与 optional array descriptor）与 Native 逐字节一致（run 46380508704 步骤 13 **success**；日志 `{"status":"PASS","typeUrl":"connectionagent.io/compiler-build-result/2","files":[...],"outputFiles":6,"transportBytes":8339}`）。
- 真实 Owner：`tests/owner` 本地 PASS（真实解包目录）；CI 未配置 `OWNER_RELEASE_TOKEN`，官方 Owner 私有资产不可匿名获取 → CI 记为 **NOT_RUN**（不可写成 PASS）。

## 5. 发布门槛清单（当前）

| 门槛 | 状态 |
|---|---|
| `/2` DTO/Manifest 正式冻结 | 候选；待独立复评 |
| CA-SL 1.6.0 正式语义消费 | PASS（语言本地范围；nullable 已完成，OAS3 子例归 AC-013-07） |
| Owner 1.6.0 真实 Package 消费 | 本地 PASS（TEST_FIXTURE_ONLY 派生 Interface Package）；CI NOT_RUN（私有仓库无凭据） |
| Provider 2.0.0 真实 Package 消费 | BLOCKED |
| 24 项 Golden 实际执行 | CI PASS（run 46380508488）：官方资产 + 摘要校验 + 逐字节溯源 + 12 项 Compiler 执行，其余 12 项 Host/Blocked 如实标注 |
| Go/Python 互操作 | CI PASS（run 46380508488，CPython 3.14.6 / protobuf 7.36.2）；nullable 三态 9/9 + optional array 三态 6/6 |
| Build/Verify 正反向 | PASS（非 OAS3 / 非 Provider） |
| Native/WASM/Chromium CI | CI PASS：Native/WASM 构建 + v1alpha5 Chromium parity + API2 Chromium Worker parity（run 46380508704，7 文件含 nullable 与 optional array protos） |
| 重复构建确定性 | PASS（逐文件字节比较） |
| 全部必需 AC 真实证据 | 未满足（AC-013-05/07、AC-029-05 BLOCKED） |

## 5.1 nullable lowering 的状态（已实现，物理编码待独立复评）

EC02 §3.5 已冻结三态语义（Missing / Explicit Null / Value）与"wrapper message 的 oneof 包含 value 与 is_null"。SR-013 AC-013-02 §4.2 第 4 条要求"使用经 AC-013-01 隔离验证的 oneof wrapper **算法**重新按 1.6.0 类型 Schema 落地"。本轮据此实现，而不是自创契约：

- wrapper 为 proto2 message，`oneof state { T value = 1; bool is_null = 2; }`，与 AC-013-01 归档的 `{ T value = 1; bool is_null = 2; }` 一致；nullable object 的 value 为嵌套 message，nullable array 的 value 为携带 `repeated T items` 的 message。
- 作者只写 `has(input.x)`、`input.x == null`、`input.x != null` 与经非空证明的值读取；lowering 将其改写为 `has(input.x)`、`has(input.x.is_null)`、`has(input.x.value)`、`input.x.value`。
- 事实只从可成立分支推导：`x == null` 成立 → present；`x != null` 成立 → present + non-null；`x == 1` 等值比较成立 → present + non-null。绝不从 false 分支推导存在性。
- 值读取要求 presence + non-null；presence 测试（`has()`）对祖先无需守卫，因为 CEL `has()` 在未设置 message 上为 false 而不是错误。

仍待独立复评的部分（本轮不做静默变更）：

1. wrapper message 命名规则（当前 `<Input_N>` 计数式，确定性但不含字段名）是否需在 EC02 冻结为语义化名称。
2. nullable array 的 value branch 采用 `{ repeated T items }` 包装 message 的形状是否需写入 EC02（EC02 未描述 array 形态）。
3. proto2 presence 作为 `has()` 实现基础是否需在 EC02 明示（当前 input descriptor 为 proto2）。

上述 1～3 都不影响三态语义，只影响 wire 形状的跨实现约定；Python 侧已按 DescriptorSet 动态发现，不硬编码名称。此前记录的"nullable 未实现 → AC-013-02 PARTIAL"已解除。

## 5.2 本轮评审整改映射（2026-11-30，代码 Head `45b0d70`）

每一项先有可复现负例，再实施修复，并补正向测试；所有失败路径都验证 `BuildResult.success=false` 且 `outputFiles=[]`。

| 评审发现 | 整改 | 测试证据 |
|---|---|---|
| `LinkCapabilities()` 按 Capability ID 去重，同一 Capability 的第二次 Procedure 使用跳过阶段检查 | `internal/sl16/binding.go`：每次 use 都调用 `resolveCapability` 做阶段校验，仅 binding 发射按 Capability 去重 | `TestCapabilityStageConflictOnSecondUse`、`TestObservationCapabilityUsedByOperationFailsClosed`、`TestCapabilityBindingUniqueForRepeatedOperationUse`、`TestBuildStageConflictProducesNoArtifact` |
| 未拒绝无 Capability 归属的 Callable export | `internal/api2/codec.go`：每个 callable 必须恰好属于一个 Skill-facing Capability | `TestValidateInterfacePackageOneToOne`（orphan 分支） |
| Snapshot 只比较 packageId/version，未比较 Publisher；manifest `files[]` 未与 snapshot 字节闭合 | `internal/sl16/binding.go`：packageId/version/publisher/languageTarget 全 tuple 比较；每个 manifest `files[].path` 必须存在于 snapshot；额外 snapshot 仍只警告（CA-SL §13 允许 unused dependency warning） | `TestContextBindingRejections`（publisher mismatch / version mismatch / manifest file missing / missing snapshot） |
| `contract.yaml.contexts` 只解析、未进入 Build；Host Context Schema-only Package 未验证；错误 alias / 未知 Schema id 未 fail-closed | 新增 `internal/sl16/contexts.go`：Context → 已声明 alias → 精确 Schema export → snapshot 文件；重复声明、未声明 alias、未知 id 全部拒绝；Build 调用该 pass | `TestContextSchemaOnlyBinding`、`TestContextBindingRejections`、`TestContextFailureProducesNoArtifact`、`TestContextRequiresNoCapabilityExport`、`TestDuplicateContextYAMLKeyFailsClosed` |
| `Procedure.inputs` 只检查 `context.` 前缀，未绑定已声明 Context 与 Schema 路径 | `internal/sl16/procedure.go` / `procedure_check.go` / `contexts.go`：结构校验 + 已声明 Context 校验 + 导出 Schema 路径（含本地 `$ref`）校验 | `TestProcedureInputCannotNameUndeclaredContext`、`TestContextInputPathBinding`、`TestContextLocalRefSourcePath` |
| `[null, T]` 被接受并转换成 `T` | `internal/sl16/schema_g4.go`：`g4TypeNames()` 只接受严格 `[T, "null"]` | `TestG4NullableUnionOrderIsStrict` |
| 缺失/不支持的 type 静默降级为 string；array item 类型忽略 nullable；optional array 无法区分 Missing/Empty/NonEmpty | `internal/sl16/when_input.go`：移除 string fallback；每个字段必须有确定映射；optional array 使用 presence wrapper；nullable item 使用逐元素 wrapper；嵌套数组使用 list message | `TestInputTypeNeverFallsBackToString`、`TestOptionalArrayUsesPresenceWrapper`、`TestOptionalArrayWrapperKeepsThreeStates`、`TestArrayItemNullableAndNestedArrayLowering`、`TestGoPythonOptionalArrayThreeStateInterop` |
| Schema Validator 接受局部 `$ref`，但 CEL Input Type Builder 直接拒绝 | `internal/sl16/when_input.go`：从已验证 closure 按 `$id`/包内路径确定性展开 `$ref`，拒绝兄弟断言关键字、未解析目标、不支持的 fragment 与循环；Schema Validator 同步拒绝不支持的 fragment/兄弟关键字 | `TestLocalRefLoweringMatchesInline`、`TestLocalRefSiblingKeywordsRejected`、`TestContextLocalRefSourcePath` |
| 嵌套 optional / nullable ancestor 的 `has()` 与短路事实需 fail-closed | 审计 `presenceExpression`/`valueExpression`/`wirePrefix`/`requireValueGuards`/`collectBranchFacts`：`has()` 只证明 presence，`!= null` 才证明非空，`== null` 只证明 presence，`||`/`!` 不放宽事实 | `TestNestedGuardAcceptedChains`、`TestNestedGuardRejectedChains`、`TestGuardLoweringOfNestedPresence` |
| 多 Skill 共享依赖可能在 Artifact 重复；未引用依赖 / 未绑定 Callable 混入 closure | `internal/sl16/binding.go`：closure 只来自实际 Capability binding 与 Context Schema 引用；Callable/Schema exports 按实际使用过滤；多 Skill 共享依赖按 DependencyID 去重；`ValidateArtifactManifest` 拒绝重复 closure entry | `TestBuildDeduplicatesSharedDependencyClosure`、`TestLinkCapabilitiesOneToOne`、`TestContextSchemaOnlyBinding`、`TestLinkCapabilitiesMissingDependencyAndSchemaOnly` |
| Context Schema 的完整 `$ref` 闭包未进入 dependency closure | `internal/sl16/contexts.go`：`schemaClosure()` 从 Context Schema export 递归跟踪 `$ref`（properties/items/additionalProperties/not/allOf/anyOf/oneOf），未解析引用或循环 fail-closed，并把可达的导出 Schema id 记入 closure | `TestContextLocalRefSourcePath`（两个 Schema exports） |
| 确定性 | descriptor/CheckedExpr/protobuf/JCS 均确定性；新增 native/WASM/Chromium fixture 覆盖 optional array | `TestLocalRefLoweringMatchesInline`、`TestOptionalArrayUsesPresenceWrapper`、Chromium run 46380508704 |

## 6. 明确不声称

- 不声称 SR-013 / SR-029 READY 或 APPROVE；只达到 **READY_FOR_INDEPENDENT_REVIEW**。
- 不声称 Compiler 3.0.0 已发布、G0 PASS 或产品合格。
- 不声称 G0-06 / G0-07 有任何进展。
- 不把 TEST_FIXTURE_ONLY 派生 manifest、本地 Owner 测试或本地 Python 互操作写成 CI 通过；CI 已实际执行的部分只按运行记录引用。
- 不声称 Provider 私有/未发布资产已消费。

## 7. 复评请求（ChatGPT / GPT-6）

1. `contracts/2` 五份 Schema 是否可作为正式冻结基线（含 `validationScope.status=STATIC_LANGUAGE_VALIDATION`、无摘要字段、Source Bundle 暂缺）。
2. §5.1 的 nullable 物理编码（wrapper 命名、nullable array value 形状、proto2 presence）与**本轮新增的 optional array presence wrapper / nullable item wrapper 物理形状**是否需在 EC02 冻结，以及当前实现是否可记为 AC-013-02 语言本地 PASS。
3. Context 绑定的证据面：Compiler 仅将 Host Context Package 纳入 `dependencyClosure` 并校验 `context.*` SourcePath，未在 Artifact Manifest 增加 contexts 字段（EC02 语义字段清单未定义该字段）。该取舍是否可接受。
4. 24 项 Golden 的 12/5/7 归属分类是否可接受为当前固定结论。
5. `OWNER_MAS_PACKAGE` 型证据因 Owner 仓库私有而无法匿名取证时，是否只能记 NOT_RUN；以及是否授权以固定摘要的发布物副本作为 vendored 输入。