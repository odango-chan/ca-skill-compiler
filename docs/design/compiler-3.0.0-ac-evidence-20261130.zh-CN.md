# Compiler 3.0.0 / API `/2` — AC 证据矩阵与移交快照

> 文档类型：实施证据矩阵（非设计权威、非发布声明）
> 状态：**READY_FOR_INCREMENTAL_INDEPENDENT_REVIEW（Script Registry / Predicate Evidence guarantee）**。PR #63 已在 `main@f14ab48` 合并，本增量在其上补齐 AC-013-02 的两个剩余实施项；不改变 SR-013 / SR-029 状态，不构成 APPROVE，不表示已发布。
> 创建日期：2026-11-30；本增量日期：2026-12-01
> 全局评审范围：继承根目录 Agent.md 的 review_scope
> 本文局部非目标：发布 Compiler 3.0.0、修改 SR 状态、把 NOT_RUN / BLOCKED 写成 PASS、冻结 Artifact `/2` 的 additive 候选字段。

## 1. 固定快照

| 项目 | 固定值 |
|---|---|
| 设计基线 | `ca-agent-next@a309537630c7c481208771147c3ea2a318144592` |
| Compiler Base | `255ab85fa5abb4b0bf36656bf64250cafebf45cb` |
| 移交 Head | `e52f60f2745b721b60da33c501ed2ee9d27b6b11` |
| 首轮整改代码 Head | `45b0d702b3da3477e475e72d7bf1eac8258751dd` |
| 首轮独立复评快照 Head | `e4b593a0ce6960988b57db33e24d83527ca1446a`（NEEDS_REVISION，P1=5/P2=5） |
| 第二轮整改代码 Head（CI 已执行） | `be19e826a570121864317d81091a5f0e000107c9` |
| 第二轮独立复评快照 Head | `2fe606743023896729513824edf2dd67eff51881`（NEEDS_REVISION，P1=3/P2=5） |
| 第三轮整改代码 Head | `097fdde282470a823aecff8a89f2c18be638c9a1` |
| 第三轮独立复评快照 Head | `daca7086936610fbd692c7042c0e4f03d0acb199`（NEEDS_REVISION，P1=5/P2=4） |
| 第四轮整改代码 Head | `2cded34794a44fe43b39609aa5d74b6c08e3b7c5` |
| 第四轮测试补充 Head（仅测试） | `7e2cb89`（新增 operation route 绕过 observation 的阶段级负例） |
| 第四轮独立复评快照 Head | `6640fb2370dcb57a5613dda9dc0534c0274404a7`（NEEDS_REVISION，P1=3/P2=1） |
| 第五轮整改代码 Head | `302d914853b24f7ac46e3de02bf7e749558a9b34` |
| 第五轮独立复评快照 Head | `5daa392c4744be06a520cb20422e85ed987b84c7`（NEEDS_REVISION，P1=1/P2=2） |
| 第六轮整改代码 Head | `aa21ce3eb6f54c698bb4d813e88109cc2e031080` |
| 第六轮独立复评快照 Head | `994af71`（Compiler Review：0 P1 / 2 P2；Next Review：0 P1 / 4 P2） |
| 第七轮测试补充 Head（仅测试） | `0ef000951654ea8f4fae29be3437d7cab2712f84`（duplicate dialect 负例） |
| 第七轮独立复评快照 Head | `657823c`（Compiler：0 P1 / 1 P2；Next：0 P1 / 2 P2） |
| 实施分支 | `feat/compiler-api2-contracts-20261130` |
| 实施 PR | [Compiler #63](https://github.com/odango-chan/ca-skill-compiler/pull/63)（Draft；最终 Head 由 PR 字段固定） |
| PR #63 合并后 main | `f14ab483c3f508bb6c2597ba7950a465d18f6ee7`（本增量基线） |
| 本增量分支 | `feat/compiler-sl16-script-evidence-20261201` |
| 本增量代码 Head | `93c306b185fc8fdcc68807c326bd905695e4c084`（Script Registry + Evidence guarantee；本地全量测试通过） |
| 本增量测试补充 Head | `3233b1d529f16e8757e70be1ee59f1aabf257a12`（仅测试 fixture：Chromium / Python interop 注册 transform Script） |
| 本增量证据 Head | PR #65 Head（docs-only；代码/测试 CI 固定引用 `3233b1d`，最终 Head 由 PR 字段固定） |
| 本增量实施 PR | [Compiler #65](https://github.com/odango-chan/ca-skill-compiler/pull/65)（Draft；Head 由 PR 字段固定，独立复评前不转 Ready、不合并） |
| P1-05 独立实施入口 | [Compiler #64](https://github.com/odango-chan/ca-skill-compiler/issues/64) |
| 门禁分析 PR | [Next #169](https://github.com/odango-chan/ca-agent-next/pull/169)（Draft） |
| 追踪 Issue | #62（OPEN） |
| CA-SL 正式输入 | `ca-sl-1.6.0` → `ce6301fd83f7e214044c7c13c3dcc400a6ec0b95` |
| Owner 正式输入 | `owner-mas-1.6.0` → `989e064cc02d4851d1e334a226bbcfd37524d5a3` |
| Provider | 最新仍 `v1.2.0`；G0-06 MISSING |
| SR-031 Source Bundle | DRAFT，未发布；AC-013-07 BLOCKED |

### 1.1 CI 运行记录（本轮实测，非推断）

| 工作流 | Run | Head | 结论 | 实际执行的步骤 |
|---|---|---|---|---|
| Compiler 3.0.0 official input gates（本增量测试补充 Head） | [46568419999](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46568419999) | `3233b1d` | success | 官方资产 digest + 24 Golden + pinned Python 环境 + Go→Python interop；Owner step **skipped / NOT_RUN**（`OWNER_RELEASE_TOKEN` 未配置） |
| CA Skill Compiler integration acceptance（本增量测试补充 Head） | [46568420021](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46568420021) | `3233b1d` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、**API2 Chromium Build+Inspect parity** |
| Documentation integrity（本增量测试补充 Head） | [46568420012](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46568420012) | `3233b1d` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（首次 push 的代码 Head，失败后由测试补充修复） | [46567530163](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46567530163) | `93c306b` | failure（如实记录） | Go→Python interop fixture 未注册 transform Script → `SCRIPT_CONTRACT_INVALID`；已在 `3233b1d` 修复，未进入产品代码 |
| CA Skill Compiler integration acceptance（首次 push 的代码 Head，失败后由测试补充修复） | [46567530151](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46567530151) | `93c306b` | failure（如实记录） | `scripts/chromium-api2.mjs` fixture 未注册 transform Script → Native build `SCRIPT_CONTRACT_INVALID`；已在 `3233b1d` 修复 |
| Documentation integrity（首次 push 的代码 Head） | [46567530212](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46567530212) | `93c306b` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第七轮测试补充 Head） | [46556941979](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46556941979) | `0ef0009` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN** |
| CA Skill Compiler integration acceptance（第七轮测试补充 Head） | [46556942034](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46556942034) | `0ef0009` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity |
| Documentation integrity（第七轮测试补充 Head） | [46556942081](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46556942081) | `0ef0009` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第六轮整改代码 Head） | [46554190255](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46554190255) | `aa21ce3` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN** |
| CA Skill Compiler integration acceptance（第六轮整改代码 Head） | [46554190051](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46554190051) | `aa21ce3` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity |
| Documentation integrity（第六轮整改代码 Head） | [46554190227](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46554190227) | `aa21ce3` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第五轮整改代码 Head） | [46550861725](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46550861725) | `302d914` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN** |
| CA Skill Compiler integration acceptance（第五轮整改代码 Head） | [46550861886](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46550861886) | `302d914` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity |
| Documentation integrity（第五轮整改代码 Head） | [46550861735](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46550861735) | `302d914` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第四轮整改代码 Head） | [46408508322](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46408508322) | `2cded34` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN**（`OWNER_RELEASE_TOKEN` 未配置） |
| CA Skill Compiler integration acceptance（第四轮整改代码 Head） | [46408508440](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46408508440) | `2cded34` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity |
| Documentation integrity（第四轮整改代码 Head） | [46408508225](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46408508225) | `2cded34` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第三轮整改代码 Head） | [46401347828](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46401347828) | `097fdde` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN**（`OWNER_RELEASE_TOKEN` 未配置） |
| CA Skill Compiler integration acceptance（第三轮整改代码 Head） | [46401347814](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46401347814) | `097fdde` | success | 全量 Go 测试、vet、Native/WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity |
| Documentation integrity（第三轮整改代码 Head） | [46401347807](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46401347807) | `097fdde` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates | [46389049615](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46389049615) | `be19e82` | success | 官方资产 + 24 Golden + 提交报告 `cmp` + Python 互操作（event/input 3 例、nullable 9 例、optional array 6 例）；Owner skipped（NOT_RUN） |
| CA Skill Compiler integration acceptance | [46389049825](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46389049825) | `be19e82` | success | 全量 Go 测试、vet、Native/WASM、CLI E2E、v1alpha5 parity、API2 Chromium **Build+Inspect** parity（7 文件 + inspection 1 依赖） |
| Documentation integrity | [46389049705](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46389049705) | `be19e82` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（首轮整改） | [46380508488](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508488) | `45b0d70` | success | 官方资产 + 24 Golden + Python 互操作 |
| CA Skill Compiler integration acceptance（首轮整改） | [46380508704](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508704) | `45b0d70` | success | 全量 Go/vet/Native/WASM/CLI/Chromium Build parity |
| Documentation integrity（首轮整改） | [46380508507](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46380508507) | `45b0d70` | success | Markdown 链接 |
| Compiler 3.0.0 official input gates（reviewed Head） | [46381396607](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46381396607) | `e4b593a` | success | 官方资产 + 24 Golden + Python 互操作 |
| CA Skill Compiler integration acceptance（reviewed Head） | [46381396675](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46381396675) | `e4b593a` | success | 全量 Go/vet/Native/WASM/CLI/Chromium Build parity |
| Documentation integrity（reviewed Head） | [46381396669](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46381396669) | `e4b593a` | success | Markdown 链接 |

`env-openamsm` 为私有仓库，官方 Owner 资产无法匿名下载。工作流因此在 `OWNER_RELEASE_TOKEN` 未配置时发布显式 NOT_RUN notice，并把 Owner 消费步骤标为 skipped，**不**把它写成 PASS。

`3233b1d` 是固定的代码 + 测试 CI Head。其后的 `ef8a4fd` 只改文档（证据矩阵 / contracts README / Provider handoff），不改变生产代码或测试；该 Head 的三套工作流（46569001422 official / 46569001539 integration / 46569001392 documentation）同样 success。PR #65 的最终 Head 由 PR 字段固定；本表只把 `3233b1d` 作为代码/测试证据的稳定引用，避免把 docs-only Head 当成新的实现证据。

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

本增量（PR #65）在 Artifact /2 上追加三类 **additive candidate**：`skills[].scripts[]`、`skills[].evidenceGuarantees[]`、`dependencyClosure[].evidenceGuaranteeExports[]`，并新增 output role `script-source` / `script-schema`。它们是 CA-SL 1.6.0 §14 对 Script 可执行文件清单与 Evidence 归属的实现需要，但不是 EC02 / SR-013 已冻结字段；独立复评确认前不得被下游当作正式消费契约。

## 3. 逐 AC 状态

| AC | 状态 | 证据 | 未满足项 |
|---|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性，不重跑） | Next 固定归档 `39ccb00…`；Issue #102 | — |
| AC-013-02 | **实现完成，待独立复评（不自称 PASS）** | 既有 1.6.0 语义全部保留；本增量新增：`internal/sl16/scripts.go` 解析/校验 `scripts/manifest.yaml`（file/entrypoint/purpose/inputSchema/outputSchema、越界、重复、Schema 闭包）；`operation.script`→transform、Predicate `evaluator.script`→predicate 引用绑定；transform arguments 绑定 inputSchema（required/未知/类型/SourcePath presence+nullability）；Predicate Script inputSchema 必须描述业务参数 + `evidence` projection；`internal/sl16/evidence_guarantee.go` 将 `evidence.requires` 链接到已声明依赖唯一 `evidenceGuarantee` export（owner + snapshot 文件存在）；R4-P1-01～03 与 R5-P1-01 已由第六轮确认关闭，第七轮 0 P1；24 项 Golden 已在 CI 实际执行 | Script Registry 与 Evidence guarantee 的**独立复评**；Host Script 执行与 Evidence Descriptor 业务语义不在 Compiler；正式 Compiler Release / 产品证据未完成 |
| AC-013-03 | **冻结候选（第六轮修订）** | 五份 Schema / DTO / 解码 / 校验保持；本增量 additive 候选：Artifact `skills[].scripts[]`（精确脚本字节 + input/output G.4 Schema 闭包 + entrypoint/purpose）、`skills[].evidenceGuarantees[]`（Predicate guarantee → dependency export/owner/sourcePath）、`dependencyClosure[].evidenceGuaranteeExports[]`；Manifest 自校验覆盖上述字段；`tests/runtime` consumer 复核不变 | 正式冻结需独立复评；`scripts[]` / `evidenceGuarantees[]` / `evidenceGuaranteeExports[]` 是 EC02 / SR-013 尚未定义的 additive candidate；真实 ca-runtime 集成仍未在 Runtime 仓执行 |
| AC-013-04 | **PARTIAL（Build/Verify 扩展验收已执行）** | 既有 Build/Verify、两次构建字节一致、篡改/缺文件/旧版本拒绝、CLI E2E、WASM、API2 Chromium parity；本增量新增 Script 字节/ Schema 闭包/Evidence binding 的 Build+Verify、determinism 与 tamper 测试 | OAS3 用例 BLOCKED；真实 Provider Package BLOCKED |
| AC-013-05 | BLOCKED | — | 前置未全 + 无发布授权 |
| AC-013-06 | **PARTIAL（实现已覆盖 Host Context）/ BLOCKED（3GPP Common + 正式输入）** | Host Context：Context → 精确 Schema export（含 Pointer/根 `$id` 规则）→ 完整 `$ref` 闭包 → Procedure.inputs；closure 只含实际引用 exports；空/evidence-only/混合 Package 拒绝；**依赖快照只解析 `manifest.files[]` 声明文件（P1-08）；OAS3 `file#/pointer` 跨文件 fragment 在 pinned 闭包内精确解析（P2-07）**；3GPP Common external requestSchema `$ref` 明确拆到 Issue #64 | SR-030 正式 Host Context Package 未发布；3GPP Common 未实现；正式正例仍 TEST_FIXTURE_ONLY；依赖 Schema 关键字级验证由 Publisher 负责 |
| AC-013-07 | BLOCKED / NOT_RUN | 外部 OAS3 在本地 G.4 路径显式 fail-closed | SR-031 Source Bundle 未发布 |
| AC-029-03/06/07 | PASS（实施范围） | 双向一对一 + orphan Callable 拒绝；每个 Procedure 使用点阶段校验；多 Skill 同 package 的 Callable/Schema exports 合并而非 first-wins | — |
| AC-029-05 | BLOCKED | 仅 TEST_FIXTURE_ONLY 算法验证 | Provider 2.0.0 / Codec READ |
| AC-029-10 | PASS（真实 Owner，TEST_FIXTURE_ONLY 派生） | `tests/owner`：22/22 binding、44 Schema exports、Verify 通过 | 正式 Publisher Interface Package 未发布 |

## 4. Golden 与互操作证据

- 24 项正式 Golden：[`tests/golden/report-20261130.json`](../../tests/golden/report-20261130.json)。CI 从官方 `ca-sl-1.6.0-language.zip` 解包执行，资产摘要 `282c088…` 校验通过，`release_provenance_test.go` 证明 vendored 文件与官方资产逐字节相同，且提交报告与新一次执行 `cmp` 逐字节一致（run 46380508488）。结果：**12 PASS** + 5 NOT_APPLICABLE_HOST + 7 BLOCKED_SR031（G0-013 已从 PASS_WITH_LIMITATION 升级为 PASS：nullable lowering 实现后仍按预期 `CEL_INVALID` 拒绝无守卫读取）。
- Go→Python：`tests/interop`。CI 使用 setup-python 3.14.6 + protobuf 7.36.2 + cel-expr-python 0.1.4，`Env.deserialize(Any)` 真实求值 3/3 一致（run 46380508488 步骤 10 **success**）。日志：`python interop: {"status": "PASS", "python": "3.14.6", "protobuf": "7.36.2", "typeUrl": "type.googleapis.com/cel.expr.CheckedExpr", ...}`。
- Nullable 三态 Go/Python：`tests/interop/verify_nullable.py` 在 Python 侧从 DescriptorSet 发现 wrapper（`connectionagent.ca.sl.v1.Input_1`），构造 Missing / Explicit Null / Concrete Value 三种输入，对 3 个程序 × 3 状态共 9 次求值全部一致。**CI 已执行**（run 46380508488）：`{"status": "PASS", ... "evaluations": 9}`。
- Optional array 三态 Go/Python：`tests/interop/verify_array.py` 从 DescriptorSet 发现 optional-array presence wrapper，构造 Missing / Empty / NonEmpty 三种输入，对 2 个程序 × 3 状态共 6 次求值全部一致。**CI 已执行**（run 46380508488）：`{"status": "PASS", ... "field": "optionalArray", "wrapper": "connectionagent.ca.sl.v1.Input_1", "evaluations": 6}`。
- Chromium Worker parity：`scripts/chromium-api2.mjs` 在真实 headless Chromium + WASM 下运行，7 个 artifact（含 nullable 与 optional array descriptor）与 Native 逐字节一致，并比较 BuildResult；同一 harness 还调用 `skillc2Inspect`，Native 与 Chromium Worker 的 DependencyInspection 投影逐字节一致（run 46389049825 **success**；日志 `{"status":"PASS",...,"inspectDependencies":1,"inspectTransportBytes":759}`）。
- Build warning：成功 BuildResult 保留 `UNUSED_DEPENDENCY` 等 warning；失败 BuildResult 无 outputFiles 且无 dependencyClosure；`assembleSkill` 失败路径保留此前已累计的 warning（P2-09）。
- 第三轮参数语义（代码 Head `097fdde`，本地实跑）：`GOWORK=off go test ./... -count=1` 全部包 PASS；`GOWORK=off go vet ./internal/... ./cmd/...` 退出 0；`gofmt -l` 无未格式化文件。新增 `internal/sl16/arguments.go`、`arguments_test.go`、`context_artifact_test.go`；目标用例 `TestProcedureArgumentsBindToCallableInputSchema`、`TestProcedureArgumentRejections`（7 子例）、`TestProcedureSourcePathTypeAndAvailability`、`TestProcedureProducerOutputSourcePath`、`TestPredicateCallBindsToDefinition`（3 子例）、`TestPredicateParameterUsesDeclaredSchema`、`TestBuildFailsClosedOnProcedureArgumentMismatch`、`TestArtifactContextBindingSelfValidation`、`TestOpenAPI3CrossFileFragmentContext`、`TestOpenAPI3CrossFileFragmentMustResolveInsideSnapshot`、`TestContextRefCannotUseUndeclaredSnapshotFile` 与 `TestBuildAssemblyFailureKeepsEarlierWarnings` 全部 PASS。CI run 46401347814 已执行同一全量测试。
- 第四轮语义（代码 Head `2cded34`，本地实跑）：`GOWORK=off go test ./... -count=1` 全部包 PASS（新增 `tests/runtime`）；`GOWORK=off go vet ./internal/... ./cmd/... ./tests/...` 退出 0；`gofmt -l` 无未格式化文件。新增用例：`TestSourcePathPresenceIsRequired`（4 子例）、`TestSourcePathHonoursOAS3Nullable`、`TestExplicitNullOnlyForNullableTarget`、`TestSourcePathUsesSourceSchemaIndex`、`TestProducerOutputUsesSourceSchemaIndex`、`TestProducerSkippedByPreconditionRouteIsUnavailable`、`TestProducerSkippedByOperationFailureIsUnavailable`、`TestProducerSkippedByOperationRouteIsUnavailable`、`TestProducerOnEveryNormalPathIsAvailable`、`TestSameNodeLaterStageCanUseEarlierProducer`、`TestPredicateLocalSchemaRequiresG4Validation`（4 子例）、`TestPredicateEvidenceShape`（5 子例）、`TestJSONPointerIsStrictRFC6901`、`TestContextExportPointerRejectsNonCanonicalForms`、`TestCrossFileRefFragmentMustBeJSONPointer`、`TestRuntimeRecoversContextFromPinnedExport`、`TestRuntimeRejectsArtifactThatDisagreesWithPinnedExport`（3 子例 + missing snapshot）。
- 第六轮语义（代码 Head `aa21ce3`，本地实跑）：`GOWORK=off go test ./... -count=1` 全部包 PASS；`go vet ./internal/... ./cmd/... ./tests/...` 退出 0；`gofmt -l` 无输出。新增用例：`TestRuntimeRejectsDuplicatePinnedSnapshotAlias`（两种顺序）、`TestRuntimeRejectsDuplicateContextBinding`（3 子例）、`TestRuntimeRejectsDuplicateDependencyClosure`。CI run 46554190255 / 46554190051 / 46554190227 已执行同一全量测试。
- 第五轮语义（代码 Head `302d914`，本地实跑）：`GOWORK=off go test ./... -count=1` 全部包 PASS；`go vet ./internal/... ./cmd/... ./tests/...` 退出 0；`gofmt -l` 无输出。新增用例：`TestSourcePathRejectsNullableAncestor`（G.4 / OAS3 两子例）、`TestInputsDerivedPathRejectsNullableAncestor`、`TestInputsDerivedPathResolves`、`TestRuntimeRejectsVersionOrPublisherDrift`、`TestRuntimeRecoversSameContextNamePerSkill`、`TestRuntimeRejectsDuplicateContextInsideSkill`。CI run 46550861725 / 46550861886 / 46550861735 已执行同一全量测试。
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
| Native/WASM/Chromium CI | CI PASS：Native/WASM 构建 + v1alpha5 Chromium parity + API2 Chromium **Build+Inspect** parity（run 46389049825，7 文件 + 1 inspection 依赖） |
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

## 5.3 首轮独立复评整改映射（NEEDS_REVISION，代码 Head `be19e82`）

首轮复评（Head `e4b593a`）结论 P0=0 / P1=5 / P2=5。本轮逐项处理；每项先加负例再修复。

| 复评项 | 整改 | 测试证据 |
|---|---|---|
| P1-01 多 Skill 共用依赖 first-wins 丢 exports | `mergeDependencies()` 对相同 identity tuple 合并 Callable/Schema exports 并排序；identity/owner/dialect 冲突 fail-closed；`ValidateArtifactManifest` 核对每个 CapabilityBinding 的 dependency/stablePackageId/callable/kind/owner/input/output Schema 均在 dependencyClosure 中 | `TestBuildMergesDifferentCapabilitiesFromSharedDependency`、`TestMergeDependenciesIdentityConflictFailsClosed`、`TestMergeDependenciesUnionsExports`、`TestValidateArtifactManifestRejectsBindingOutsideClosure` |
| P1-02 Context Schema export 的 ID/Pointer 未进入闭包 | `ContextBinding` 增加 Pointer；`exportedRoot()` 应用 RFC 6901 Pointer；根 `$id` 存在时必须等于 export ID，缺失时使用 manifest export ID；closure 始终包含选中 export ID，并纳入可达 `$id` / 指针 export ID / 无指针文件 export ID | `TestContextExportWithoutRootIDStillEntersClosure`、`TestContextExportRootIDMismatchRejected`、`TestContextExportPointerSelectsSubschema`、`TestContextExportInvalidPointerRejected`、`TestContextPointerRefClosureKeepsExportedSubschemas` |
| P1-03 相对 `$ref` 用字符串替换而非 RFC 3986 | 新增 `refpath.go`：`path.Clean` 归一化、URI-reference 拒绝 scheme/authority/query/fragment/绝对路径、根内包含检查；G.4 Validator、CEL Input Builder、Context resolver 共用 | `TestParentRelativeRefPicksParentNotDecoy`、`TestMultiLevelRelativeRefResolvesWithinSkillRoot`、`TestRelativeRefCannotEscapeSkillRoot`、`TestContextParentRelativeRefPicksParentNotDecoy`、`TestReferenceCandidatesRejectNonLocalForms` |
| P1-04 Schema-only 不变量未强制 | `interface-package.schema.json`：exports minItems=1 + 无 capability/callable 时必须含 Schema 且不含 evidenceGuarantee；`dependency-inspection.schema.json`：schema-only 必须 schemaExports≥1；Go `ValidateInterfacePackage` 与 `Inspect` 同步；invalid package 不再投影为 schema-only | `TestValidateInterfacePackageSchemaOnlyInvariants`、`TestInspectRejectsInvalidSchemaOnlyPackageWithoutProjection`、`TestInspectValidSchemaOnlyRoleRequiresSchema`、API2 Schema cases |
| P1-05 3GPP Common requestSchema 外部 `$ref` | 明确列为独立实施项 [Compiler #64](https://github.com/odango-chan/ca-skill-compiler/issues/64)；AC-013-06 保持 PARTIAL，不在本 PR 冒充完成 | Issue #64 验收映射；AC-013-06 状态 |
| P2-01 Inspect 未复用 snapshot identity/file closure | 抽出 `decodeSnapshot()`，Build 与 `Inspect` 共用 manifest 字节、identity tuple、`files[]` 闭合校验；invalid snapshot 不投影 | `TestInspectRejectsPublisherIdentityMismatch`、`TestInspectRejectsManifestFileMissingFromSnapshot` |
| P2-02 decoder 与 JSON Schema required/failure 条件 | BuildRequest/BuildResult/DependencyInspection/Artifact/InterfacePackage decoder 强制 required 字段与数组；failed BuildResult 禁止 dependencyClosure；JSON Schema 同步 | `TestDecodeRequiredArrayFields`、`TestFailedBuildResultRejectsDependencyClosure`、`build result failure carries no dependency closure` |
| P2-03 Build 成功吞 warning | 成功 BuildResult 保留并去重 warning；失败结果同时携带 warning + error | `TestBuildSuccessKeepsWarningDiagnostics` |
| P2-04 ContextBinding 被 Build 丢弃 | Artifact 新增可选 `skills[].contextBindings[]`（Compiler-owned /2 additive 字段，Docs 已同步）；每个 binding 必须指向 dependencyClosure 的 stablePackageId + schemaId；Runtime 恢复路径 `context.<name>` → binding → closure schema export 有测试 | `TestContextSchemaOnlyBinding`（Runtime 恢复）、`TestContextBindingMustBeCoveredByDependencyClosure`、artifact schema case |
| P2-05 WASM 未暴露 Inspect | `skillc2Inspect` 加入 WASM；Chromium harness 同时比较 Build 产物与 DependencyInspection | `scripts/chromium-api2.mjs`（run 46389049825，`inspectDependencies=1`）、API2 contract README |

`contextBindings[]` 是针对 P2-04 的 Artifact 设计修订：EC02 候选语义字段清单未定义该字段，因此它是显式 additive proposal，需在独立复评中确认；在确认前不声称 Artifact 已正式冻结。第二轮复评确认该字段方向可保留，但要求 Next 中央设计与 Runtime consumer 同步（见 §5.4）。

## 5.4 第二轮独立复评整改映射（NEEDS_REVISION，代码 Head `097fdde`）

第二轮复评（Head `2fe6067`）结论 P0=0 / P1=3 / P2=5，其中 P1-05 已正确拆分到 Issue #64。本轮逐项处理；每项先有可复现负例再修复。

| 复评项 | 整改 | 测试证据 |
|---|---|---|
| P1-06 Operation / Observation / Predicate 参数无语义绑定 | 新增 `internal/sl16/arguments.go`：Operation/Observation `arguments` 按链接后的 Callable Input Schema 校验 required、未声明参数、重复参数、标量与 SourcePath 类型、nullability；Predicate 调用按 `Predicate.parameters` 顺序校验存在性/arity/类型；SourcePath 支持 `context.<name>.<field>...`、`inputs.<name>...`、`<node>.<stage>.output...` 且 Producer 必须支配当前节点或处于更早阶段；整数可赋给 number，nullable 源不得赋给非 nullable 目标 | `TestProcedureArgumentsBindToCallableInputSchema`、`TestProcedureArgumentRejections`、`TestProcedureSourcePathTypeAndAvailability`、`TestProcedureProducerOutputSourcePath`、`TestPredicateCallBindsToDefinition`、`TestPredicateParameterUsesDeclaredSchema`、`TestBuildFailsClosedOnProcedureArgumentMismatch` |
| P1-07 允许整 Context 隐式复制 | `splitContextSource()` 只接受 `context.<name>.<field>[.<nested>...]`；`context.<name>` 在 Procedure.inputs 解析与 arguments 解析中均拒绝；`validateContextSourcePath` 空 rest 明确失败 | `TestParseProcedureStructural`（whole context 负例）、`TestProcedureSourcePathTypeAndAvailability`（whole Context 负例 + nested `$ref` 正例） |
| P1-08 未列入 `manifest.files[]` 的额外快照文件仍可被 `$ref` 解析 | `decodeSnapshot()` 新增 `unexpectedSnapshotFiles()`：快照只允许 manifest 自身与 `files[]` 声明文件，其余 `DEPENDENCY_FILE_UNEXPECTED` fail-closed；`newSnapshotSchemaIndex()` 同时按 allowlist 过滤，避免解析顺序差异 | `TestContextRefCannotUseUndeclaredSnapshotFile`、`TestOpenAPI3CrossFileFragmentMustResolveInsideSnapshot` |
| P2-06 ContextBinding Manifest 自校验不足 | `ValidateArtifactManifest()` 增加：同一 schemaId 不得绑定多个 Context name；binding dialect 必须等于 dependencyClosure 的 `SchemaExportRef.dialect`；pointer 使用严格 RFC 6901 校验（`~` 仅允许 `~0`/`~1`），export pointer 同规则 | `TestArtifactContextBindingSelfValidation` |
| P2-07 OAS3 跨文件 fragment 引用未支持 | `resolveTarget()` 支持 `file#/pointer` 与 `#/pointer`，按声明文件解析 JSON Pointer；`schemaClosure()` 改为按“实际到达的 Schema 节点”映射所有 export（whole-file / 同文件 pointer / 跨文件 pointer），不再依赖引用写法 | `TestOpenAPI3CrossFileFragmentContext`、`TestOpenAPI3CrossFileFragmentMustResolveInsideSnapshot` |
| P2-08 外部 Context Schema 未复用 G.4 Validator | 明确责任边界：依赖 Package 的 Schema 关键字级语义（G.4 闭合 / 禁用关键字、OAS3 原生语义）由 Publisher 在发布 Package 时验证；Compiler 只验证身份、指针对、可达闭包与 SourcePath 类型一致性，并在 `validationScope.notValidated` 声明 `dependency-schema-keyword-validation`。正式证据需 SR-030 发布后补齐 | EC02 §10.6 / F08 §3 设计同步；`validationScope` 断言 |
| P2-09 assembleSkill 失败丢失先前 warning | `buildOnce()` 在 `assembleSkill` 失败路径合并已累计 warning 与装配错误 | `TestBuildAssemblyFailureKeepsEarlierWarnings` |
| 额外：Predicate 参数声明 key/value 倒置 | `parsePredicateDefinition()` 按 CA-SL 1.6.0 `map(ParameterName: Type)` 解析（此前把类型当 name、name 当类型，导致规范正例 `- request: schemas/...` 被误读）；同一 Predicate 内重复参数名拒绝 | `TestParsePredicatesStructural`（`- requestType: string`）、`TestPredicateParameterUsesDeclaredSchema` |

`validationScope.validatedPasses` 现列为 `author-structure`、`g4-request-schema`、`cel-when`、`capability-binding`、`context-binding`、`procedure-arguments`、`source-path-presence`、`producer-stage-availability`、`predicate-signature`、`predicate-local-schema`、`predicate-evidence`；`notValidated` 保留 `runtime-selection`、`provider-package-consumption`、`production-qualification`，并声明 `script-registry-binding`、`dependency-schema-keyword-validation`、`predicate-evidence-guarantee-link`。Script Registry 的 `scripts/manifest.yaml` 解析、Script inputSchema 绑定与 Script 资源闭包不在本 PR 范围，未列为已验证。

## 5.5 第三轮独立复评整改映射（NEEDS_REVISION，代码 Head `2cded34`）

第三轮复评（Head `daca708`，代码 `097fdde`）结论 P0=0 / P1=5 / P2=4。本轮逐项处理；每项先有可复现负例再修复。

| 复评项 | 整改 | 测试证据 |
|---|---|---|
| P1-09 SourcePath 不检查 presence、忽略 OAS3 nullable | `walkSchemaPath()` 逐层计算 guaranteed-present（父节点 present 且字段在该层 `required`）；`validateValue()` 对可能 Missing 的 SourcePath 报 `SOURCE_NOT_AVAILABLE`（不隐式转 null）；`schemaNodeType()` 识别 OAS3 `nullable:true` 与 G.4 `[T,"null"]`；nullable 源不得赋给非 nullable 目标 | `TestSourcePathPresenceIsRequired`（4 子例）、`TestSourcePathHonoursOAS3Nullable`、`TestExplicitNullOnlyForNullableTarget` |
| P1-10 Producer 只按 Node dominator | 新增 `producer_flow.go`：以阶段为顶点建立 CFG，`must` 数据流只把“正常完成”的阶段传播到后继；precondition/operation 的失败路由绕过 Producer 时下游不可用 | `TestProducerSkippedByPreconditionRouteIsUnavailable`、`TestProducerSkippedByOperationFailureIsUnavailable`、`TestProducerSkippedByOperationRouteIsUnavailable`、`TestProducerOnEveryNormalPathIsAvailable`、`TestSameNodeLaterStageCanUseEarlierProducer` |
| P1-11 SourcePath 最终 `$ref` 用目标 index | `resolveSourcePath()` 返回 `resolvedPath{node,path,index,present}`；`walkSchemaPath()` 在最后字段用来源 index 继续 dereference；`sourceType()` 不再接收目标 index | `TestSourcePathUsesSourceSchemaIndex`（Context 终字段跨包同名 decoy 正负例）、`TestProducerOutputUsesSourceSchemaIndex`（Producer 输出终字段 decoy 正负例） |
| P1-12 Predicate 本地 Schema 未走 G.4 | `localSchemaRoot()` 调用 `ValidateLocalRequestSchema()` 做 G.4 + 闭包验证，并只允许解析验证后的 root/resources | `TestPredicateLocalSchemaRequiresG4Validation`（open object / forbidden keyword / unresolved ref / escape ref 负例 + 合法正例） |
| P1-13 Predicate Evidence 无校验 | `validatePredicateEvidence()` 按官方 `predicates.schema.json` 校验闭合 evidence 对象、必需 `requires`、非空字符串数组，并拒绝引用未声明参数 | `TestPredicateEvidenceShape`（missing requires / empty evidence / undeclared parameter / empty list / non-string 共 5 子例 + 合法正例） |
| P2-10 显式 null 与作者 Schema 不一致 | 显式 `!!null` 仅在目标 Schema nullable 时接受，否则 `INPUT_TYPE_MISMATCH` | `TestExplicitNullOnlyForNullableTarget` |
| P2-11 JSON Pointer 不够严格 | 单一 `jsonPointer()` 解析 RFC 6901 fragment：必须以 `/` 开始、`~` 仅 `~0`/`~1`、数组索引仅规范十进制；export Pointer 与 `$ref` fragment 共用 | `TestJSONPointerIsStrictRFC6901`、`TestContextExportPointerRejectsNonCanonicalForms`、`TestCrossFileRefFragmentMustBeJSONPointer`、`TestOpenAPI3CrossFileFragmentContext` |
| P2-12 ContextBinding 缺 Runtime pinned-export 校验 | 新增 `RecoverContextBindings()`：以 Artifact 字节 + pinned snapshot 重新校验 dependency identity、Schema ID、dialect、schemaPath、pointer 并解析 root；`tests/runtime` 作为独立 consumer 测试 | `TestRuntimeRecoversContextFromPinnedExport`、`TestRuntimeRejectsArtifactThatDisagreesWithPinnedExport`（schemaPath / pointer / dialect / missing snapshot） |
| P2-13 SR-030 Publisher Schema 关键字验收 | Next SR-030 新增 AC-030-06 与验收矩阵（open object、forbidden keyword、ref siblings、unresolved/escape ref），当前 NOT_RUN；`dependency-schema-keyword-validation` 保持 notValidated | Next SR-030 v0.1.15；Compiler 侧无正式 Publisher 证据 |

## 5.6 第四轮独立复评整改映射（NEEDS_REVISION，代码 Head `302d914`）

第四轮复评（Head `6640fb2`）结论 P0=0 / P1=3 / P2=1：P1-10～P1-13、P2-10/11/13 关闭，新增 nullable ancestor 与 Runtime recovery 三项 P1。

| 复评项 | 整改 | 测试证据 |
|---|---|---|
| R4-P1-01 `required` 不等于非 null：SourcePath 可穿过 required-but-nullable ancestor | `walkSchemaPath()` 在下降前检查当前节点的 nullability；required-but-nullable（G.4 `[object,"null"]` / OAS3 `nullable:true`）即 `SOURCE_NOT_AVAILABLE`；`resolvedPath.nonNull` 用于最终 nullability 判定。另修复 `Procedure.inputs` 解析：此前把 Context 名当作 input 键，导致 `inputs.<name>` 无法解析；现按作者键名绑定 | `TestSourcePathRejectsNullableAncestor`（G.4 / OAS3 两子例）、`TestInputsDerivedPathRejectsNullableAncestor`、`TestInputsDerivedPathResolves` |
| R4-P1-02 Runtime pinned recovery 未对比 version / publisher | `RecoverContextBindings()` 在解析 export 前比较 alias + stablePackageId + version + publisher 完整 tuple；version 不一致 `DEPENDENCY_ID_MISMATCH`，publisher 不一致 `DEPENDENCY_PUBLISHER_MISMATCH` | `TestRuntimeRejectsVersionOrPublisherDrift` |
| R4-P1-03 多 Skill 的 Context name 被全局合并 | 恢复结果改为 `map[skillName]map[contextName]RecoveredContext`；同一 Skill 内重名仍拒绝，跨 Skill 同名合法 | `TestRuntimeRecoversSameContextNamePerSkill`、`TestRuntimeRejectsDuplicateContextInsideSkill` |
| R4-P2-01 Next SR-013 文档头仍写 AC-013-02 PASS | Next SR-013 v0.2.52 文档头、产品实施摘要、AC 表与 SR 总索引统一为 PARTIAL（待第五轮确认）；EC02 v0.2.27 同步 nullable ancestor 与按 Skill 作用域恢复 | Next PR #176；`docs/SR/SR-013` |

## 5.7 第五轮独立复评整改映射（NEEDS_REVISION，代码 Head `aa21ce3`）

第五轮复评（Head `5daa392`）结论 P0=0 / P1=1 / P2=2：R4-P1-01～03 关闭，新发现 Runtime 恢复入口重复输入未 fail-closed，以及 Next 文档状态时点 / 发布口径矛盾。

| 复评项 | 整改 | 测试证据 |
|---|---|---|
| R5-P1-01 Runtime recovery 重复输入被静默覆盖 / 忽略 | `RecoverContextBindings()` 先调用 `ValidateArtifactManifest()`，再显式拒绝重复 pinned snapshot alias（与顺序无关）、同一 Skill 内任何重复 Context name（含完全相同的重复项）、重复 dependencyClosure entry；不再 last-one-wins 或按 dep/schema 相同而忽略 | `TestRuntimeRejectsDuplicatePinnedSnapshotAlias`（两种顺序）、`TestRuntimeRejectsDuplicateContextBinding`（identical / same-identity-different-pointer / different-path / different-dialect 四子例）、`TestRuntimeRejectsDuplicateDependencyClosure` |
| R5-P2-01 SR-013 AC 表时点落后 | Next SR-013 v0.2.53 把 AC-013-02 行更新为“第五轮整改完成，待本轮（第六轮）确认”，文档头与 SR 总索引同步 | Next PR #176；`docs/SR/SR-013` |
| R5-P2-02 上游发布状态跨文档矛盾 | EC02 v0.2.28 / SR-004 v0.2.35 / SR-016 v0.3.45 / SR-030 v0.1.17 拆开表述：CA-SL 1.6.0 语言资产已发布；MAS Owner 1.6.0 Package 已发布（SR-025 整项仍 DRAFT）；Host Context Package 未发布；Compiler 3.0.0 / API `/2` 的正式 DTO、Manifest Golden、产品验收与 Release 未完成 | Next PR #176 |

## 5.8 第六轮复评跟进（定向整改，代码 Head 仍为 `aa21ce3`）

第六轮复评确认 Runtime P1 已关闭（0 P1），剩余为测试矩阵补强与 Next 文档同步。本轮只做定向跟进，不重开已关闭项。

| 跟进项 | 处理 | 证据 |
|---|---|---|
| Runtime 重复 Context 缺 dialect 负例 | `TestRuntimeRejectsDuplicateContextBinding` 增加 same-identity / different-dialect 子例，与 pointer / path 子例并列 | `tests/runtime/consumer_test.go`；CI run 46556941979 / 46556942034 / 46556942081 |
| SR-004 §4.1/§4.2 仍称 CA-SL 1.6.0 未发布 | Next SR-004 v0.2.36：Artifact 支持矩阵与设计依赖改为“语言 Schema/Profile/Golden 已发布；Compiler 3.0.0 / API `/2` 与 Bundle 未发布” | Next PR #176 |
| SR 总索引 SR-013 旧轮次 | Next SR 总索引 v0.3.121：统一为“第六轮复评后 P1 已关闭，待第七轮定向复评确认” | Next PR #176 |
| SR-013 引用 EC02 旧版本 | Next SR-013 v0.2.54 设计依据改为 EC02 v0.2.28；SR-016/SR-030 引用同步 | Next PR #176 |
| 两个 PR 描述未更新 | PR #63 与 Next #176 描述重写为当前快照与评审时点 | GitHub PR #63 / #176 |

第七轮复评（Head `657823c`）结论 Compiler 0 P1 / 1 P2、Next 0 P1 / 2 P2。Compiler 唯一 P2 是本文 §6 的旧轮次入口措辞；本轮已改为 final targeted 入口并明确它不是 SR 设计门禁。Next P2（SR-013 AC 表残留“Runtime P1 未确认”措辞、SR-030 未区分 CA-SL 语言 Schema/Golden 与 Compiler Interface Package Schema/Golden）在 PR #176 同批修复。

## 5.9 本增量：Script Registry 与 Predicate Evidence guarantee（代码 Head `93c306b`）

PR #63 合并后，AC-013-02 的剩余两项按独立实施入口处理：Script Registry 输入绑定、Predicate Evidence guarantee 归属。每项先有可复现负例，再实施，并在同一个 Build/Verify 路径上验证失败无部分产物。

| 项目 | 实现 | 测试证据 |
|---|---|---|
| `scripts/manifest.yaml` 结构 | `internal/sl16/scripts.go`：唯一根 `scripts`；Script ID 唯一；只允许 `file` / `entrypoint` / `purpose` / `inputSchema` / `outputSchema`；未知字段、空 registry、重复 ID 拒绝 | `TestScriptRegistryRejections`（unknown field / empty registry / duplicate） |
| 文件与入口 | `file` 必须为 `scripts/*.py` 且存在于 Skill Package；拒绝 `..`、反斜杠、`//`、冒号；`entrypoint` 必须是文件内**唯一顶层** `def`/`async def`（Python AST 不在 Compiler 内，使用文本顶层检查并在 §6 声明边界） | `TestScriptRegistryRejections`（registry file absent / entrypoint not top level / escaping path） |
| 用途与 Schema | `purpose` 仅 transform / predicate；transform 必须有 `outputSchema`，predicate 必须没有；input/output Schema 必须是 `schemas/*.schema.yaml`、存在且通过既有 G.4 闭包门禁 | `TestScriptRegistryRejections`（transform without outputSchema / predicate with outputSchema / open input Schema） |
| 引用绑定 | `operation.script` → 已登记 `purpose=transform`；Predicate `evaluator.script` → 已登记 `purpose=predicate`；未声明或 purpose 不符拒绝 | `TestScriptRegistryRejections`（undeclared / purpose mismatch） |
| transform arguments | 复用参数绑定 pass：按 Script inputSchema 校验 required、未知参数、重复参数、字面量类型、SourcePath presence / nonNull / 来源 index；错误归一到 `SCRIPT_CONTRACT_INVALID`；失败无 outputFiles | `TestScriptTransformArgumentsBindToInputSchema`（4 负例）；`TestScriptRegistryBindsTransformAndBuildsArtifact`（正例） |
| Predicate Script 输入 | inputSchema 必须描述全部业务参数 + 保留 `evidence` projection `{parameter: {refs: string[]}}`；每个参数 required；primitive 类型必须一致；额外属性拒绝；业务参数名 `evidence` 拒绝 | `TestPredicateScriptInputContract`（正例 + 4 负例） |
| Evidence guarantee 归属 | `internal/sl16/evidence_guarantee.go`：每个 `evidence.requires` guarantee 必须在已声明依赖中解析到**唯一** `evidenceGuarantee` export；接受精确 export ID、`alias::exportId`、`alias.exportId`；owner 与 `manifest.files[]` 路径在 pinned snapshot 内存在；零匹配 / 多匹配 / 重复引用 fail-closed | `TestPredicateEvidenceGuaranteeLink`（3 种引用形式）、`TestPredicateEvidenceGuaranteeRejections`（unknown / unknown alias / ambiguous） |
| Artifact 投影 | `skills[].scripts[]` 只含被引用 Script：精确脚本字节 + input/output G.4 Schema 闭包（确定性编号）+ entrypoint/purpose/sourcePath；`skills[].evidenceGuarantees[]` 记录 pred/参数/原始引用/dependency/export/owner/sourcePath；`dependencyClosure[].evidenceGuaranteeExports[]` 只含实际消费的 guarantee | `TestScriptRegistryBindsTransformAndBuildsArtifact`、`TestPredicateEvidenceGuaranteeLink`、`TestEvidenceArtifactSelfValidation` |
| Manifest 自校验 / Verify | `/2` Schema 与 Go codec 校验 Script/Schema artifact 是 `compiledFiles`、source 在 `sourceFiles`、transform 必须有 outputSchema、predicate 不得有、evidence binding 与 closure 的 export/owner/sourcePath 一致；Verify 拒绝篡改的脚本字节 | `TestScriptArtifactSelfValidationAndTamper`、`TestEvidenceArtifactSelfValidation`、`TestBuildIsByteDeterministicAndVerifyRejectsTamper` |
| 验证范围 | `validatedPasses` 增加 `ca-sl-1.6.0.script-registry`、`ca-sl-1.6.0.script-contract`、`ca-sl-1.6.0.predicate-evidence-guarantee-link`；`notValidated` 移除 `script-registry-binding` / `predicate-evidence-guarantee-link`，新增 `script-execution` | `TestScriptRegistryBindsTransformAndBuildsArtifact`（scope 断言） |

本增量本地执行（代码 Head `93c306b`；测试补充 Head `3233b1d`）：

```text
GOWORK=off go test ./... -count=1   -> 全部包 PASS
GOWORK=off go vet ./...             -> 退出 0
gofmt -l <changed files>            -> 无输出
node scripts/chromium-api2.mjs      -> {"status":"PASS", "outputFiles":9, "inspectDependencies":1}
```

CI（`3233b1d`）：official input gates 46568419999 / integration 46568420021 / documentation 46568420012 全部 success；official workflow 实际执行 CA-SL 资产 digest、24 Golden、pinned Python 环境与 Go→Python interop；Owner 私有包步骤仍 **skipped / NOT_RUN**（`OWNER_RELEASE_TOKEN` 未配置），不计 PASS。首次 push 的 `93c306b` 在 Chromium 与 Python interop fixture 上失败，原因是这两处测试 fixture 未随新规则注册 transform Script；修复仅改测试 fixture（`3233b1d`），产品实现未变。

`/2` 新增字段是 **additive candidate**：`skills[].scripts[]`、`skills[].evidenceGuarantees[]`、`dependencyClosure[].evidenceGuaranteeExports[]` 以及 `script-source` / `script-schema` role。EC02 / SR-013 当前没有这些字段名，因此本增量只把它们记录为“待独立评审确认的候选”，不冻结、不宣称正式 Artifact。

**明确未验证的边界：**

- Host Script Runner 的执行、超时、outputSchema 运行期校验与 PredicateEvaluationResult 运行期语义不在 Compiler；`script-execution` 在 `notValidated`。
- Evidence Descriptor 文件的 `authority` / `fact` / `scope` / `correlation` / `freshness` 业务语义由 Publisher / Owner 负责；Compiler 只证明 export identity、owner、sourcePath 与 pinned snapshot presence。`dependency-schema-keyword-validation` 仍在 `notValidated`。
- transform arguments 的 SourcePath 目前覆盖 `context.` / `inputs.` / `<node>.<stage>.output` 的既有语义；Predicate Script 的 Schema-reference 参数只校验属性存在与 primitive 类型，不做跨 Schema 深度等值证明。

## 6. 明确不声称

- 不声称 SR-013 / SR-029 READY 或 APPROVE；本增量只达到 **READY_FOR_INCREMENTAL_INDEPENDENT_REVIEW**。这是 Compiler 实施证据入口，不是 SR-013 / SR-029 的独立 SR 设计门禁，也不改变任何 SR 状态。
- 不声称 Compiler 3.0.0 已发布、G0 PASS 或产品合格。
- 不声称 G0-06 / G0-07 有任何进展。
- 不把 TEST_FIXTURE_ONLY 派生 manifest、本地 Owner 测试或本地 Python 互操作写成 CI 通过；CI 已实际执行的部分只按运行记录引用。
- 不声称 Provider 私有/未发布资产已消费。
- 不声称 Host Script 执行或 Script Runner 语义已由 Compiler 实现；`script-execution` 在 `notValidated` 中声明。
- 不声称依赖 Package 的 Schema 关键字级验证已实现；`dependency-schema-keyword-validation` 在 `notValidated` 中声明。
- 不声称 Evidence Descriptor 的业务语义（Authority / Scope / Correlation / Freshness）已由 Compiler 验证；Compiler 只解析 export identity / owner / sourcePath / snapshot presence。
- 不在独立复评确认前把 AC-013-02 记为 PASS；当前状态为“实现完成，待独立复评”。
- 不声称 Artifact /2 已冻结，或 `contextBindings[]` / `scripts[]` / `evidenceGuarantees[]` / `evidenceGuaranteeExports[]` 已定稿。

## 7. 历史复评请求与当前增量复评

### 7.1 第七轮历史复评请求（已完成；仅供追溯，不作为当前待办）

1. 第七轮新增 `TestRuntimeRejectsDuplicateContextBinding` 的 dialect 子例；pointer / path / dialect / identical 四类重复 Context 负例已补齐并通过验证。
2. Next PR #176 第六轮 P2（SR-004 发布状态、SR 总索引轮次、SR-013 对 EC02 的引用及 PR 描述）已整改并经第七轮复核。
3. R5-P1-01 与 R4-P1-01～03、P1-10～P1-13、P2-10/11/13 的关闭状态已按对应轮次证据复核；第七轮未发现新增 P1。
4. `tests/runtime` 作为 Compiler consumer 复核证据的边界已明确；ca-runtime 真实集成仍未执行，不将前者冒充后者。
5. 24 项 Golden 仍按 12 PASS / 5 NOT_APPLICABLE_HOST / 7 BLOCKED_SR031 分类；Owner 私有包仍为 `SKIPPED / NOT_RUN`。

### 7.2 本增量复评范围（PR #65，代码 Head `93c306b`）

1. CA-SL 1.6.0 §8.2 / §8.3 的 Script Registry 结构、file/entrypoint/purpose/Schema 规则是否被完整且不过度解释地实现。
2. transform arguments 绑定 inputSchema 的诊断与失败边界是否与既有 Capability arguments 语义一致；Predicate Script 的 `evidence` projection 形状是否覆盖规范要求。
3. `evidence.requires` 的三种 author 引用形式（精确 ID / `alias::exportId` / `alias.exportId`）是否应只保留一种；Evidence guarantee 的“归属”是否满足 AC-013-02，还是必须解析 Descriptor 业务语义。
4. Artifact `scripts[]` / `evidenceGuarantees[]` / `dependencyClosure[].evidenceGuaranteeExports[]` 作为 additive candidate 的字段命名与形状是否可接受；是否应进入 EC02 / SR-013 后再冻结。
5. 顶层 `def` 文本检查 entrypoint 的边界是否可接受，或必须引入 Python AST；以及 `script-execution` 继续留在 `notValidated` 是否足够。
6. 保持 `tests/runtime` 与 ca-runtime 真实集成的证据边界、Golden 12/5/7 分类及 Owner `NOT_RUN` 状态；不将 Artifact `/2`、`contextBindings[]`、Compiler 3.0.0 或相关 Provider / Package 的未冻结、未验收、未发布状态升级。

## 8. 修订记录

| 日期 | 修改前 Head | 章节 | 修改内容 | 原因 |
|---|---|---|---|---|
| 2026-12-01 | `3233b1d529f16e8757e70be1ee59f1aabf257a12` | §1、§5.9、§8 | 回填本增量 CI：`3233b1d` 三套工作流 success；如实记录 `93c306b` 首次 push 的 Chromium / interop fixture 失败与测试补充修复 | CI 实际执行必须按真实 Head 记录，不能只写本地 PASS；失败原因与修复范围也要可追溯 |
| 2026-12-01 | `93c306b185fc8fdcc68807c326bd905695e4c084` | 文档头、§1、§2、§3、§5.9、§6、§7、§8 | 在 PR #63 合并后的 `main@f14ab48` 上记录 Script Registry 与 Predicate Evidence guarantee 实施：registry/引用/参数/inputSchema/guarantee 链接、Artifact additive 字段、validationScope、测试与未验证边界；AC-013-02 改为“实现完成，待独立复评” | PR #63 合并时 AC-013-02 的剩余未实现项明确为 Script Registry 输入绑定与 Evidence guarantee 归属；本增量按独立实施 PR #65 收敛，不把实现当成独立复评 PASS |
| 2026-12-01 | `2edf723c554211c712c7c54d9cc2c92334ea50ef` | §3、§7、§8 | 将 AC-013-02 当前状态同步至第六、七轮独立复评结论；明确 Runtime P1 已关闭而 AC 仍 PARTIAL 的未实现原因；将第七轮复评请求归档为历史记录并列出最终定向复评范围 | 最终定向复评发现活动 AC 表与后续评审记录时点不一致，且已完成请求仍显示为当前待办 |
