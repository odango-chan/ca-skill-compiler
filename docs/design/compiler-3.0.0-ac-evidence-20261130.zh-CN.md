# Compiler 3.0.0 / API `/2` — AC 证据矩阵与移交快照

> 文档类型：实施证据矩阵（非设计权威、非发布声明）
> 状态：**POST_MERGE_EVIDENCE（Compiler #92 merge `a31f3718`、Runtime #187 merge `f193039e`；Gate A 收档 `APPROVE_FOR_READY`、Gate B `FROZEN`（PR #94 merge `deb3f31d`）；main `contracts/2.status=FROZEN`；未创建 Tag/Release，不改变 SR-013 / SR-029 状态，不构成 AC PASS，不表示已发布）**。
> 创建日期：2026-11-30
> 全局评审范围：继承根目录 Agent.md 的 review_scope
> 本文局部非目标：发布 Compiler 3.0.0、修改 SR 状态、把 NOT_RUN / BLOCKED 写成 PASS。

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
| 实施分支 | `feat/compiler-api2-contracts-20261130`（已合并入 main 的 #63） |
| 实施 PR | [Compiler #63](https://github.com/odango-chan/ca-skill-compiler/pull/63)（MERGED；第七轮复评快照基线） |
| P1-05 独立实施入口 | [Compiler #64](https://github.com/odango-chan/ca-skill-compiler/issues/64)（OPEN；本切片实施入口） |
| 第八轮实施分支 | `feat/compiler-sl16-oas3-request-schema-20261201` |
| 第八轮实施 Head（首轮 CI 已执行） | `60149592479d1dea66929838496367fab48d6d95` |
| 第八轮实施 PR | [Compiler #66](https://github.com/odango-chan/ca-skill-compiler/pull/66)（**MERGED**，merge `0ddfc8b`） |
| 门禁分析 PR | [Next #169](https://github.com/odango-chan/ca-agent-next/pull/169)（Draft） |
| 追踪 Issue | #62（OPEN） |
| 合并基线（main） | `0edefe7`（#68 合并后）；串行合并顺序 #67 → #69 → #65 → #66 → #68 |
| 合并提交 | #67 `6c315b3`、#69 `8c71882`、#65 `fe0aeb1`、#66 `0ddfc8b`（rebase head `8f9dc25`）、#68 `0edefe7`（rebase head `cc94c7a`） |
| 跨仓基线（第十/十一轮） | `ca-client-tools@b3314ad`（Publisher `/2` + 真实 pinned-Compiler CI 门禁）、`ca-skill-compiler@a7c6a84`（真实 Publisher 原生 `/2` 包消费门禁）、`ca-skills@8bae7fb`（SR-031 工具合并）、`ca-runtime@0a880e7`（`/2` 最小消费包合并）；均未发布 Release |
| 独立复评 | #67 Review `6127560746`（APPROVE_FOR_MERGE）；#69 `6127561086`（APPROVE_FOR_MERGE）；#65×#66 联合复评 `6127596037`（PAIR_APPROVED_FOR_SERIAL_MERGE）+ #66 rebase 复审评论；#68 `6127596406`（APPROVE_FOR_MERGE）+ rebase 复审评论。全部 0 P1，P2 为非阻断整改项 |
| CA-SL 正式输入 | `ca-sl-1.6.0` → `ce6301fd83f7e214044c7c13c3dcc400a6ec0b95` |
| Owner 正式输入 | `owner-mas-1.6.0` → `989e064cc02d4851d1e334a226bbcfd37524d5a3` |
| Provider | 最新仍 `v1.2.0`；G0-06 MISSING |
| SR-031 Source Bundle | DRAFT，未发布；AC-013-07 BLOCKED |

### 1.1 CI 运行记录（本轮实测，非推断）

| 工作流 | Run | Head | 结论 | 实际执行的步骤 |
|---|---|---|---|---|
| Compiler 3.0.0 official input gates（第八轮 07d Head） | [46586422175](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46586422175) | `0100f96` | success | 官方资产 + 24 Golden + Python 互操作；**Go→Python `TestGoPythonExternalOAS3InputInterop` PASS（9/9 evaluations，CPython 3.14.6 / protobuf 7.36.2）**；Owner step skipped / NOT_RUN |
| CA Skill Compiler integration acceptance（第八轮 07d Head） | [46586422151](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46586422151) | `0100f96` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium parity（含 `oas3-when` fixture，10391 transport bytes） |
| Documentation integrity（第八轮 07d Head） | [46586422158](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46586422158) | `0100f96` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第八轮外部 OAS3 Head） | [46582198144](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582198144) | `6014959` | success | 官方资产 + 24 Golden + Python 互操作；Owner step **skipped / NOT_RUN** |
| CA Skill Compiler integration acceptance（第八轮外部 OAS3 Head） | [46582198180](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582198180) | `6014959` | success | 全量 Go tests / vet、Native、WASM、CLI E2E、v1alpha5 parity、API2 Chromium Build+Inspect parity（含外部 OAS3 Build parity） |
| Documentation integrity（第八轮外部 OAS3 Head） | [46582198096](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582198096) | `6014959` | success | Markdown 链接与公共文档索引 |
| Compiler 3.0.0 official input gates（第八轮文档 Head） | [46582760878](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582760878) | `418ffb1` | success | 同上；本 Head 仅追加 CI 记录与复评范围文档 |
| CA Skill Compiler integration acceptance（第八轮文档 Head） | [46582760892](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582760892) | `418ffb1` | success | 同上 |
| Documentation integrity（第八轮文档 Head） | [46582760905](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46582760905) | `418ffb1` | success | Markdown 链接与公共文档索引 |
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

### 1.2 合并后 CI 与复评记录（第九轮，2026-12-01）

| 工作流 | Head | 结论 | 证据 |
|---|---|---|---|
| 三个 workflow（official inputs / integration acceptance / documentation integrity） | #66 rebase head `8f9dc25` | success | run 46608757838 / 46608757848 / 46608757895 |
| 三个 workflow | #68 rebase head `cc94c7a` | success（official-inputs 首次外部 release 下载 HTTP 618 瞬时失败，rerun 后 success） | run 46610364301（rerun）/ 46610364215 / 46610364218 |
| 三个 workflow | main `0ddfc8b`（#66 merge） | success | run 46609115730 / 46609115723 / 46609115674 |
| 三个 workflow | main `0edefe7`（#68 merge，最终基线） | success | run 46610757624 / 46610757617 / 46610757595 |
| 真实 Owner 1.6.0 门禁 | 本机合并基线 `0edefe7` + pinned `owner-mas-1.6.0` | **PASS**（22/22 binding、44 Schema exports、Verify 通过、无 digest），CI Owner step 仍 NOT_RUN（`OWNER_RELEASE_TOKEN` 未配置） | §4 本机实测 |
| 真实 Provider 2.0.0-rc.1 candidate 消费 | 本机合并基线 `0edefe7` + `ca-client-tools/dist/provider-2.0.0-rc.1/interface` | **PASS（TEST_FIXTURE_ONLY）**；不是 Provider 2.0.0 验收，G0-06 仍 MISSING | §4 本机实测 |

| 当前 Compiler 基线（第 28 轮） | `6d31737`（main；含发布流水线 #81、闭环矩阵 #82–#85） |
| 当前 Publisher 基线 | `99541d9`（main；原生 `/2` 输出 + 授权门禁 + dry-run 布局修复） |
| 当前 SR-031 基线 | `e9a5bf9`（main；工具/候选锁/bridge/readiness + guarded release） |
| 当前 Runtime 基线 | `ce919a4`（main；consumer 包 + handoff fixture + drift guard + wiring 方案） |
| 当前 Studio 基线 | `9505e9f`（main；只读迁移清单；迁移 BLOCKED_EXTERNAL_INPUT） |
| 闭环状态矩阵 | `docs/design/api2-closure-status-20261201.zh-CN.md`（§1 闭环边；§2.1–§2.3 发布验证证据） |
| AC-013-03 冻结评审输入 | `docs/design/ac-013-03-field-freeze-input-20261201.zh-CN.md` |

## 2. `/2` 机器契约（AC-013-03）

| 契约 | API 身份 | Schema |
|---|---|---|
| BuildRequest | `connectionagent.io/compiler-build-request/2` | [`contracts/2/build-request.schema.json`](../../contracts/2/build-request.schema.json) |
| BuildResult | `connectionagent.io/compiler-build-result/2` | [`contracts/2/build-result.schema.json`](../../contracts/2/build-result.schema.json) |
| DependencyInspection | `connectionagent.io/compiler-dependency-inspection/2` | [`contracts/2/dependency-inspection.schema.json`](../../contracts/2/dependency-inspection.schema.json) |
| Runtime Artifact | `connectionagent.io/compiler-artifact/2` | [`contracts/2/artifact-manifest.schema.json`](../../contracts/2/artifact-manifest.schema.json) |
| Interface Package | `connectionagent.io/interface-package/2` | [`contracts/2/interface-package.schema.json`](../../contracts/2/interface-package.schema.json) |

`languageTarget=connectionagent.io/v1.6.0`；Compiler 版本 `3.0.0`；全部对象 `additionalProperties:false`；无 `sha256`/`digest`/签名；旧 v1alpha5 请求 fail-closed。Go DTO 与严格解码在 `internal/api2`；契约形状测试 14/14；DTO↔Schema 回环测试通过。`DependencyInspection /2` 已由 [`internal/sl16/inspect.go`](../../internal/sl16/inspect.go) 产生，并接入 `skillc2 inspect`；它区分 capability roots 与 schema-only closure。

Provider 2.0.0 交付面：[`contracts/2/contract-package.json`](../../contracts/2/contract-package.json) 以机器可读清单列出五份契约的 `apiVersion`、`$id`、`languageTarget` 与状态；Gate B Freeze PR #94 已合并；main `contracts/2/contract-package.json.status=FROZEN`。契约冻结不代表 Compiler 3.0.0 已发布。[`contracts/2/PROVIDER-HANDOFF.md`](../../contracts/2/PROVIDER-HANDOFF.md) 说明 Publisher 必须产出什么、Compiler 会拒绝什么（含逐项诊断码）。[`internal/api2/contract_package_test.go`](../../internal/api2/contract_package_test.go) 对该清单、Schema `$id`、Go 常量与"无摘要机制"做 fail-closed 校验。

**状态：main 的 `contracts/2` 已于 2026-12-02 通过 PR #94 正式冻结（merge `deb3f31d`）；Compiler 3.0.0 仍 NOT_RELEASED，产品 AC 不因此自动 PASS。**

### 2.1 EC02 §10 中央设计一致性审计（2026-12-01）

对 Next EC02 §10（Capability 静态链接与 Runtime Artifact v2 绑定）逐条对照 1.6.0 管线实现，供独立复评核对：

| EC02 条款 | 要求 | 实现与证据 | 状态 |
|---|---|---|---|
| §10.2-1 | Capability 必须已列同一 Skill `Contract.capabilities` | `contract.go` 校验；`CAPABILITY_NOT_GRANTED` 测试 | 已实现 |
| §10.2-2 | 依赖闭包中恰好一个 Package 导出该 Capability | `binding.go`；`CAPABILITY_UNRESOLVED` / `CAPABILITY_AMBIGUOUS`（本轮补 `TestCapabilityAmbiguousAcrossDependencies`） | 已实现 |
| §10.2-3 | Capability 的 Callable membership 恰好 1 | `CAPABILITY_CALLABLE_CARDINALITY_INVALID` 测试 | 已实现 |
| §10.2-4 | Callable 只归属一个 Skill-facing Capability | `CALLABLE_CAPABILITY_CARDINALITY_INVALID` 测试 | 已实现 |
| §10.2-5 | Owner / ID / kind / Effect / Input·Output Schema 唯一一致 | `api2.ValidateInterfacePackage` + `CAPABILITY_SCHEMA_MISMATCH` / `CAPABILITY_BINDING_MISSING` | 已实现 |
| §10.2-6 | operation / observation 与 kind、Effect 匹配 | `CAPABILITY_PHASE_KIND_MISMATCH` 测试 | 已实现 |
| §10.2-7 | 复用 Schema closure / Evidence / Scope / Reconcile 校验 | Schema closure + Evidence guarantee link（PR #65）；Scope/Mutation/Reconcile 不属于 `/2` Compile 输入，Reconcile 无 export kind 可表达 | 实现 + 边界说明 |
| §10.2-8 | 未使用的 Grant 报 `CAPABILITY_GRANT_UNUSED` | `procedure_check_test.go` | 已实现 |
| §10.2 Schema-only | Schema-only Package 不产生 Capability/Callable，仍进入 Schema closure | AC-013-06 测试组 | 已实现 |
| §10.3 | `capabilityBindings[]` 字段完整、Procedure 保留 `capabilityId` | `types.go` / manifest Schema / `ValidateArtifactManifest` 测试 | 已实现 |
| §10.4 | 18 个稳定诊断 | 审计：18/18 由 1.6.0 管线发射，18/18 有单测（本轮补齐 `CAPABILITY_AMBIGUOUS`） | 已实现 |
| §10.4 失败行为 | 错误返回完整诊断 + 空 OutputFiles，无部分 Artifact、无旧版 fallback | `failedResult` / legacy 拒绝测试 | 已实现 |
| §10.5 | 无 digest/签名/Trust Registry；仅 1.6.0 | `contract_package_test.go`、api2 契约测试 | 已实现 |
| §10.6 | contextBindings 不变量 + Runtime 恢复算法 | `tests/runtime`；ca-runtime 真实集成未执行 | 实现完成，Runtime 集成 BLOCKED |

> AC-013-03 冻结评审输入包见 [ac-013-03-field-freeze-input-20261201.zh-CN.md](ac-013-03-field-freeze-input-20261201.zh-CN.md)；Gate B 冻结记录与 SHA-256 输入快照见 [api2-contract-freeze-record-20261202.zh-CN.md](api2-contract-freeze-record-20261202.zh-CN.md)。

## 3. 逐 AC 状态

| AC | 状态 | 证据 | 未满足项 |
|---|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性，不重跑） | Next 固定归档 `39ccb00…`；Issue #102 | — |
| AC-013-02 | **实现完成并已合入 main（PR #65 merge `fe0aeb1`）；独立复评已记录（联合复评 Review `6127596037`，0 P1；2 个 P2 待整改）；不自称 PASS** | `internal/sl16`：Contract/Procedure/Predicates 解析；when；G.4 校验与闭包；nullable lowering；SourcePath 逐层 presence 与 nonNull；阶段级 Producer 可用性；Predicate 本地 Schema 与 Evidence 校验；参数绑定与签名；**Script Registry（`scripts/manifest.yaml` 结构/file/entrypoint/purpose/inputSchema/outputSchema、引用绑定、transform 参数绑定、Predicate `evidence` projection）**；**`evidence.requires` → 依赖声明唯一 `evidenceGuarantee` export（owner/sourcePath/pinned snapshot）**；Artifact additive 字段 `skills[].scripts[]` / `skills[].evidenceGuarantees[]` / `dependencyClosure[].evidenceGuaranteeExports[]`；合并后 `validationScope` 已把 `script-registry` / `script-contract` / `predicate-evidence-guarantee-link` 移入 validatedPasses（`script-execution` 仍 notValidated）；24 项 Golden CI 实际执行 | AC-013-02 的剩余项转为正式发布证据（Compiler 3.0.0 Release / 产品验收）；本证据矩阵不把「已合并 + 复评通过」升级为 AC PASS，发布仍未授权 |
| AC-013-03 | **Gate A APPROVE_FOR_READY；Gate B FROZEN（PR #94 MERGED）** | `contracts/2` 五份 Schema；Compiler #92 merge `a31f3718`；Runtime #187 merge `f193039e`；Gate B exact-head review 与 CI；真实 handoff 4/4 字节一致；A 组字段语义与 Compiler/Runtime 一致 | 契约族已冻结但未发布；下游 Provider 仍须等待 Compiler/Provider 各自 Release；Runtime 产品接线未执行，AC-013-03 不因此 PASS |
| AC-013-04 | **PARTIAL** | `internal/sl16/build.go` Build/Verify；两次构建字节一致；篡改/缺文件/旧版本拒绝；CLI E2E；WASM；API2 Chromium **Build+Inspect** parity（run 46389049825）；Go→Python nullable 9/9 + optional array 6/6；**本轮新增外部 OAS3 根与输入型 when 的 Build/Verify 正反向（descriptor/manifest 篡改、缺文件、多余文件、`check` 三宿主一致）** | 正式 SR-031 OAS3 Golden 仍 BLOCKED；真实 Provider Package BLOCKED |
| AC-013-05 | BLOCKED | — | 前置未全 + 无发布授权 |
| AC-013-06 | **PARTIAL（Host Context 已实现；外部 OAS3 requestSchema 根别名 + CEL 输入类型推导已实施，待独立复评） / BLOCKED（SR-031 正式 3GPP Common Package + 正式输入）** | Host Context：Context → 精确 Schema export（含 Pointer/根 `$id` 规则）→ 完整 `$ref` 闭包 → Procedure.inputs；closure 只含实际引用 exports；空/evidence-only/混合 Package 拒绝；**依赖快照只解析 `manifest.files[]` 声明文件（P1-08）；OAS3 `file#/pointer` 跨文件 fragment 在 pinned 闭包内精确解析（P2-07）**；本轮新增：Skill-owned `requestSchema` 纯 `$ref` 别名 → 已声明依赖 alias → 精确 openapi-3.0 Schema export → pinned snapshot 内完整 OAS3 `$ref` 闭包 → Artifact `rootLocation`/`resources[]`/`dependencyClosure`；输入型 `when` 的类型推导（07d）已实现（Issue #64） | SR-030 正式 Host Context Package 未发布；SR-031 正式 3GPP Common Package 未发布；正式正例仍 TEST_FIXTURE_ONLY；依赖 Schema 关键字级验证由 Publisher 负责 |
| AC-013-07 | **BLOCKED / NOT_RUN（正式 Source Bundle 未发布）**；实现切片见 §5.9 | 外部 OAS3 在本地 G.4 路径显式 fail-closed；跨文件 fragment 仅在声明文件与 pinned 闭包内解析；本轮新增别名导入、OAS 3.0 keyword 闭包校验、**07d CEL 输入类型推导**、07f 失败隔离、07h optional enum fixture、07i 开放对象、07j Artifact dialect closure 与 Runtime 侧 pinned 恢复 | SR-031 Source Bundle 未发布；07a/07b/07g 正式 dependency kind / wire / Golden 未冻结 |
| AC-029-03/06/07 | PASS（实施范围） | 双向一对一 + orphan Callable 拒绝；每个 Procedure 使用点阶段校验；多 Skill 同 package 的 Callable/Schema exports 合并而非 first-wins | — |
| AC-029-05 | BLOCKED | 仅 TEST_FIXTURE_ONLY 算法验证 | Provider 2.0.0 / Codec READ |
| AC-029-10 | **PASS（本机真实 Owner 1.6.0 资产，PR #67 修复后复现；CI Owner step 仍 NOT_RUN）** | `tests/owner`（PR #67 合并后，main `0edefe7` + pinned `owner-mas-1.6.0`）：22/22 Capability binding、22 Callable identity/Effect/Owner 与真实 Owner 契约一致、44 Schema exports、`Verify` 通过、manifest 无 digest；原 `arguments: {}` 与 required Callable Input Schema 冲突已按 CA-SL 1.6.0 §5.3/§6.2 用 `contexts` + `inputs` 绑定修复。CI 未配置 `OWNER_RELEASE_TOKEN` → 官方 Owner 门禁 NOT_RUN（不得写成 CI PASS） | CI Owner 门禁仍 NOT_RUN（私有资产凭据缺失）；正式 Publisher Interface Package 未发布 |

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
- 真实 Owner：原记录为 `tests/owner` 本地 PASS（真实解包目录）；**2026-12-01 复现审计未能复现**（见 §5.10）。CI 未配置 `OWNER_RELEASE_TOKEN`，官方 Owner 私有资产不可匿名获取 → CI 记为 **NOT_RUN**（不可写成 PASS）。

- **合并后本机完整复测（最终基线 `0edefe7`，2026-12-01）**：`GOWORK=off OWNER_MAS_PACKAGE=<owner-mas-1.6.0> PROVIDER_RC_PACKAGE=<provider-2.0.0-rc.1/interface> go test ./... -count=1` → **全部包 PASS**（含 `tests/owner` 真实 Owner 门禁与 `tests/provider` 真实 Provider candidate）；`go vet ./...` 退出 0；`CGO_ENABLED=0 go build ./...` 与 `GOOS=js GOARCH=wasm go build ./cmd/skillc-wasm` 成功。CI 在 main `0edefe7` 的三个 workflow 亦 success（见 §1.2）。

## 5. 发布门槛清单（当前）

| 门槛 | 状态 |
|---|---|
| `/2` DTO/Manifest 正式冻结 | 候选；待独立复评 |
| CA-SL 1.6.0 正式语义消费 | PASS（语言本地范围；nullable 已完成，OAS3 子例归 AC-013-07） |
| Owner 1.6.0 真实 Package 消费 | **PASS（本机真实资产，PR #67 修复后，见 §5.10 与本轮 §1.2）**；CI NOT_RUN（私有仓库无凭据） |
| Provider 2.0.0 真实 Package 消费 | **TEST_FIXTURE_ONLY 可消费（PR #69）**；正式 Provider 2.0.0 Package / 验收 BLOCKED；G0-06 MISSING |
| Publisher `/2` 原生输出 | **IMPLEMENTED CANDIDATE（ca-client-tools #49 merged `a9d4fde`）**：只输出 `connectionagent.io/interface-package/2` + `languageTarget=connectionagent.io/v1.6.0`，`files[]{path}` 无 digest；pinned schema blob `f3ae1fd…` 与 Compiler `contracts/2` 逐 blob 相同；Compiler 侧已用**真实 native `/2` 包**（非派生）执行 `TestRealPublisherInterfacePackage`：`DecodeInterfacePackageJSON` + `ValidateInterfacePackage` + Build/Verify 全部 PASS；CI 由 `.github/workflows/ca-sl-v1alpha5-wait-ast.yml` 检出 pinned `ca-client-tools@a9d4fde`、生成真实 `/2` 包后执行该门禁。Publisher CI 亦改为检出 pinned Compiler `996b536` 构建 `skillc2` 真实运行 `/2` 链接门禁。**未发布 Release、非 Provider 2.0.0 验收、G0-06 仍 MISSING** |
| 24 项 Golden 实际执行 | CI PASS（run 46380508488）：官方资产 + 摘要校验 + 逐字节溯源 + 12 项 Compiler 执行，其余 12 项 Host/Blocked 如实标注 |
| Go/Python 互操作 | CI PASS（run 46380508488，CPython 3.14.6 / protobuf 7.36.2）；nullable 三态 9/9 + optional array 三态 6/6 |
| Build/Verify 正反向 | PASS（含外部 OAS3 根与输入型 when 的 TEST_FIXTURE_ONLY 正反向；正式 SR-031 Golden 与 Provider 仍 BLOCKED） |
| Native/WASM/Chromium CI | CI PASS：Native/WASM 构建 + v1alpha5 Chromium parity + API2 Chromium **Build+Inspect** parity（run 46389049825，7 文件 + 1 inspection 依赖） |
| 重复构建确定性 | PASS（逐文件字节比较） |
| 外部 OAS3 requestSchema 根别名 + 07d 输入类型推导（实现切片） | 已实现；本地与 CI 测试 PASS（§5.9）；正式 SR-031 Source Bundle / 正式 Golden 未发布 → **不构成 AC-013-06 / AC-013-07 PASS** |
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
| P2-06 ContextBinding Manifest 自校验不足 | `ValidateArtifactManifest()` 增加：Context name 仅在单个 Skill 内唯一；同一 schemaId 可被多个不同 Context name 合法复用；binding dialect 必须等于 dependencyClosure 的 `SchemaExportRef.dialect`；Context pointer 可选但必须与 export pointer 精确相等，并按严格 RFC 6901 规则校验（`~` 仅允许 `~0`/`~1`） | `TestArtifactContextBindingSelfValidation` |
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

## 5.9 外部 OAS3 requestSchema 根别名（Issue #64 实施切片，代码待 PR 固定）

SR-013 AC-013-06 的剩余硬门槛是"Skill-owned requestSchema 引用已声明 Schema-only 依赖的精确 Schema export"。本轮按 Issue #64 的实施范围落地，但仍不把它写成 AC PASS：正式 SR-031 Source Bundle 未发布，本轮全部正例仍是 TEST_FIXTURE_ONLY。

| 实施项 | 实现 | 测试证据 |
|---|---|---|
| 作者语法（待独立复评确认拼写） | `skills/<skill>/schemas/req.schema.yaml` 只含一个 `$ref: <alias>::<exportId>`，无兄弟 Schema 关键字；alias 必须由同一 Contract 声明，export 必须是 `dialect: openapi-3.0` 且 Pointer 为 `#/components/schemas/...` | `TestExternalRequestSchemaAliasRejections`（6 子例）、`TestExternalRequestSchemaUndeclaredAlias`、`TestExternalRequestSchemaUnknownExportID` |
| 链接 pass | `internal/sl16/external_schema.go`：`ParseExternalRequestSchema` 在 Check 识别纯别名；`linkExternalRequestSchema` 在 `LinkCapabilities` 中绑定 alias → 精确 export → pinned snapshot，fails closed on 未声明 alias / 未知 export / 非 OAS3 target / dangling pointer / manifest 外文件 / 逃逸或循环 `$ref` / 重复 pinned alias | `TestExternalRequestSchemaLinkRejections`（13 子例）、`TestExternalRequestSchemaDuplicateSnapshotAliasRejected`、`TestExternalRequestSchemaBuildFailureHasNoArtifact` |
| OAS 3.0 语义 | 只按 OAS 3.0 Schema Object 关键字闭包校验（`nullable` / `allOf` / `anyOf` / `oneOf` / `discriminator` / `format` / `pattern` / 省略 `additionalProperties` 保持开放）；JSON-Schema-2020-only 关键字显式拒绝，不投影、不改写、不复制原件 | `TestExternalRequestSchemaKeepsOpenObjectOpen`、`TestExternalRequestSchemaLinkRejections`（`JSON-Schema-only keyword` / `unsupported JSON-Schema keyword` / `ref cycle` / `ref carries sibling keywords`） |
| Artifact `/2` | `requestSchema.rootDialect=openapi-3.0`、`rootLocation={dependencyId,sourceFile,pointer}`、`resources[]` 逐项 external pinned reference；不生成 `request-schema/g4/**`，原 OAS3 bytes 不进入 outputFiles；`dependencyClosure` 含该 Schema-only Package 与全部可达 export；`when` 仅在输入型时记录 `requestSchemaRef` | `TestExternalRequestSchemaBuildArtifact`、`TestExternalRequestSchemaCrossFileClosure`、`TestExternalRequestSchemaArtifactSelfValidation` |
| 消费者复核 | `internal/api2/codec.go` 校验 OAS3 root/resource 的 dependency 覆盖、dialect、POSIX sourceFile、`#/` Pointer 与重复资源；新增 `sl16.RecoverRequestSchemaRoots` 以 Artifact 字节 + pinned snapshot 复核完整 identity tuple 并返回 pinned 根节点 | `TestExternalRequestSchemaArtifactSelfValidation`、`tests/runtime/oas3_request_schema_test.go`（正例 + 8 漂移负例） |
| 多依赖 / 多 Skill 合并（07g 离线 Build/Verify 切片） | 外部 OAS3 closure 与 Capability / Host Context closure 在同一 Skill 合并，按 alias 去重、exports 并集、排序与身份冲突 fail-closed；两个 Skill 共享同一外部依赖时 closure 只保留一项，`when` 元数据按 Skill 作用域记录，仅实际输入型的那一个声明 resolved 位置 | `TestExternalRequestSchemaMergesWithCapabilityAndContextDependencies`、`TestExternalRequestSchemaSharedAcrossTwoSkills` |
| CEL 输入类型推导（07d） | `internal/sl16/when_oas3.go`：从 pinned OAS 3.0 闭包构建与 G.4 等价的 presence 模型（`map[string]fieldInfo`）与 proto2 descriptor，复用同一 guard/lowering/emit 尾部；`anyOf`/`oneOf` 只暴露全部分支均声明且同类型的字段（全部 required 才无条件可读），sibling 属性按 AND 合并，`allOf` 按交集组合，`nullable` 保留 EC02 三态 wrapper（含 nullable 组合节点与 required-but-nullable），optional 需 `has()` 守卫，对象数组/嵌套数组/逐元素 nullable 与 G.4 一致，CEL 保留字属性名在 link 期拒绝，递归/无类型 Schema fail-closed；snapshot-less `Check` 报显式边界，Build 与 `CheckRequest`（`skillc2 check` / `skillc2Check`）完成类型化，Artifact 增加 `ca-sl-1.6.0.oas3-when-input-typing` pass | `when_oas3_test.go`（标量/守卫、三态、nullable 组合、required-nullable、optional array、对象/嵌套数组、anyOf、oneOf 歧义、allOf、sibling 组合、嵌套组合、跨文件 `$ref`、open object、CEL 保留字、确定性、非法 Schema）、`TestExternalRequestSchemaInputWhenBuildsAgainstPinnedClosure`、`TestExternalRequestSchemaInputWhenRejections`、`TestExternalRequestSchemaCheckRequestTypesInputWhen`、`TestExternalRequestSchemaVerifyRejectsTamper`（4 类篡改）、`TestCLICheckIsSnapshotAware`、Go→Python `verify_oas3.py`（9 次求值 PASS，CPython 3.14.6 / protobuf 7.36.2）、Chromium `oas3-when` + `check` parity |
| 07h / 互操作 / parity | 07h 的 optional string enum（`SmContextCreateData.requestType`）正负例由 `TestOAS3WhenScalarAndPresence` 覆盖；外部输入型的 CheckedExpr/DescriptorSet 为标准 protobuf，Python 侧动态发现 wrapper 后 9/9 求值一致；Native/WASM/Chromium 对 `oas3-when` fixture 逐字节一致，且 **`check` 结果 Native/Chromium Worker 完全一致**（`skillc2Check` 改为 `CheckRequest`，含 `TARGET_MISSING` 口径）。**CI 已实际执行**：run 46586422175、46586422151 | `TestOAS3WhenScalarAndPresence`、`TestGoPythonExternalOAS3InputInterop`、`TestCLICheckIsSnapshotAware`、`scripts/chromium-api2.mjs` |
| 模糊测试 | `FuzzExternalOAS3WhenTyping` 以随机 pinned OAS 3.0 Schema bytes + 随机 when 表达式驱动 Build：断言不 panic、失败无 Artifact、两次 Build 的文件集与字节确定性一致。本地 45s / 30,851 execs / 18 interesting 无 crash；CI 只跑种子语料（毫秒级） | `FuzzExternalOAS3WhenTyping` |

仍未完成（不得声称 PASS）：

1. SR-031 正式 Source Bundle / `dependencyKind` 与 wire 字段未冻结，正式正例与 Golden 仍 NOT_RUN（07a/07b/07g）。
2. 依赖 Schema 关键字级语义仍由 Publisher 负责，`dependency-schema-keyword-validation` 继续在 `notValidated`。
3. 别名 `<alias>::<exportId>` 拼写在 CA-SL 1.6.0 §12.1 中留给 Compiler Owner，需独立复评确认后才能称为冻结。
4. 07d 的边界：可满足分支判定按"所有分支均视为可满足"处理；`additionalProperties` 开放对象不暴露未声明字段；递归 OAS3 Schema 一律 fail-closed。这些边界需独立复评确认。

## 5.10 Owner 1.6.0 门禁复现性审计（2026-12-01，发现项）

本轮在复现 Compiler 3.0.0 official input gates 时，对 `tests/owner`（AC-029-10 / Owner 1.6.0 真实 Package 消费）做了独立复现，结果与既有文档不一致，单独记录如下。

**复现方法**

- 使用与 workflow 完全一致的 pinned 资产：`env-openamsm` Release `owner-mas-1.6.0`，zip SHA256 = `a4d5272b8a71ca673293eb837834d588465cb5b6a7e8279da5f4f2a68a99d027`（与 `.github/workflows/compiler-3.0.0-official-inputs.yml` 一致，本地校验通过）。
- 全新解压到临时目录，`OWNER_MAS_PACKAGE=<unzip dir> GOWORK=off go test ./tests/owner -count=1 -v`。
- 分别在 `main@f14ab48`、`#65` 分支、`#66` 分支及两者合并预览分支上执行，结果一致。

**结果**

- 四个树上 `TestRealOwner16Binding` 全部 FAIL，诊断均为 `INPUT_TYPE_MISMATCH` / `required Callable Input Schema argument is missing`（如 `psi`、`ue_identity`、`dnn`、`sNssai` 等）。
- 直接原因：测试在 `tests/owner/owner_binding_test.go:256` 构造派生 Procedure 时固定写入 `arguments: {}`，而真实 Owner Callable 的 Input Schema 在根上声明了 `required` 属性；PR #63 引入的参数绑定门禁（EC02 §10.4 `INPUT_TYPE_MISMATCH`）会拒绝缺失的必填参数。
- 影响面：该门禁在 CI 因 `OWNER_RELEASE_TOKEN` 未配置而 **NOT_RUN**，所以从未被 CI 发现；本文此前记录的「`tests/owner` 本地 PASS（真实解包目录）」**在 current main + pinned 资产下不可复现**。此问题与本 PR（#66）及 #65 无关，`main` 上同样失败。

**待独立复评决定（不自行改变语义）**

1. 修正 `tests/owner` 派生 Procedure：为所有 required Callable input 提供满足类型的绑定来源（需要 typed SourcePath 或显式的测试专用输入），使真实 Owner 门禁重新可复现。
2. 或重新评审「`arguments` 是否必须绑定 Callable Input Schema 的全部 required 属性」这条 #63 引入的语义（若允许 Host 运行期补齐，则应显式记录在 EC02 / Artifact 契约中）。
3. 在决定之前，AC-029-10 与「Owner 1.6.0 真实 Package 消费」门槛保持 **NOT_REPRODUCED / NOT_RUN**，不得按既有文档写成 PASS。

**修复跟踪（2026-12-01）**：CA-SL 1.6.0 §5.3 / §6.2 明确要求每个调用点的 `arguments` 参数名/数量/类型匹配目标 Callable Input Schema，因此上述第 1 项是唯一符合冻结规范的修法（不是语义变更）。已提交独立修复 [Compiler #67](https://github.com/odango-chan/ca-skill-compiler/pull/67)：派生 Procedure 用 `Contract.contexts` + `inputs` 绑定真实 Owner input Schema 的 required 属性，并用 pinned 资产复测 `TestRealOwner16Binding` PASS（22/22 binding、44 Schema exports、Verify 通过）；同时补上 integration workflow 的 `tests/**` 路径过滤器。该 PR 已于第九轮独立复评通过并合并（Review 6127560746，merge 6c315b3）；合并后的本机真实资产复测为 PASS（22/22 Capability binding、44 Schema exports、Verify 通过、无 digest），本节 NOT_REPRODUCED 相应更正为「本地 PASS（TEST_FIXTURE_ONLY 派生）」，CI Owner 步骤仍为 NOT_RUN（无 token，不得写成 CI PASS）。

## 5.11 第九轮：五 PR 串行合并与独立复评记录（2026-12-01）

| PR | 内容 | 结论 | 复评留痕 | 合并 |
|---|---|---|---|---|
| #67 | 真实 Owner 门禁 required Callable inputs 绑定修复（test-only） | APPROVE_FOR_MERGE，0 P1 | Review `6127560746` | `6c315b3` |
| #69 | 真实 Provider 2.0.0-rc.1 candidate 的 `/2` 消费测试（test-only） | APPROVE_FOR_MERGE，0 P1 | Review `6127561086` | `8c71882` |
| #65 | Script Registry 输入绑定 + Predicate Evidence guarantee 归属 | 联合复评 PAIR_APPROVED_FOR_SERIAL_MERGE，0 P1 | Review `6127596037`（联合） | `fe0aeb1` |
| #66 | 外部 OAS3 requestSchema 根别名 + 07d CEL 输入类型推导 | 同上（先 #65 后 #66） | 同上 + rebase 复审评论（head `8f9dc25`） | `0ddfc8b` |
| #68 | Publisher v1alpha1 → `/2` 迁移差异文档（仅文档） | APPROVE_FOR_MERGE（明确非 Publisher 实现） | Review `6127596406` + rebase 复审 | `0edefe7` |

- 合并顺序为串行：#67 → #69 → #65 → #66 → #68；#66/#68 在合并前 rebase，冲突按协调语义解决（外部 OAS3 link 进入 `Link()`、`validationScope` 单点合并、HANDOFF 文档 union）。
- **P2 待整改项（非阻断）**：(1) #66 的 CI 证据表已在本节 §1.2 补齐；(2) validationScope 语境已按合并树更新（见 §3 AC-013-02）；(3) #66 §5.10 Owner 门禁状态已由本轮更新为 PASS（本机真实资产）；(4) `contracts/2` 的 `scripts[]`/`evidenceGuarantees[]` 等 additive candidate 仍需独立冻结评审。
- 未升级任何 AC 为 PASS：AC-013-03 的 `/2` wire contract 已冻结但产品验收仍未 PASS；AC-013-04/06 仍 PARTIAL、AC-013-07 仍 BLOCKED、AC-013-05 仍 BLOCKED；发布授权与 Compiler 3.0.0 Tag/Release 仍未发生。

## 5.12 跨仓 `/2` 消费闭环状态（第二十八轮更新，2026-12-01）

> 本轮把第十轮的快照更新到当前真实状态；细节证据同时收敛在 `docs/design/api2-closure-status-20261201.zh-CN.md`（§1 闭环边、§2.1–§2.3 发布资产/dry-run/跨资产证据）。**更新状态不等于升级 AC，也不等于发布。**

| 环节 | 状态 | 证据 | 未完成 / 边界 |
|---|---|---|---|
| Compiler 3.0.0 `/2` | 实现已合并 main `6d31737`；#63/#65/#66/#67/#68/#69/#72/#74/#75/#76/#78/#80/#81 均合并，独立复评留痕（0 P1） | 本文件 §1–§5.11；main 三 workflow CI success；真实资产全量 `go test ./...` PASS；guarded release pipeline（`.github/workflows/compiler-3.0.0-release.yml`）dry-run 真实 success（run 46641006536）且授权尝试被 fail-closed 拒绝（run 46641062434） | 未创建 Tag、未发布 Release；AC 状态不升级 |
| Publisher `/2` | **IMPLEMENTED CANDIDATE**（main `99541d9`）；原生 `/2` 输出 + 双向真实跨仓 CI 门禁 + release 授权门禁 | 生成包无 digest；pinned schema blob `f3ae1fd…` 一致；Publisher CI 检出 pinned Compiler 构建 `skillc2` 真实执行 `/2` 链接门禁；Compiler CI 检出 pinned Publisher 生成 native `/2` 包并执行消费；**release dry-run 真实 success**（run 46648768409；artifact 12,066,679 B；含真实 `/2` 门禁 PASS），首次 dry-run 暴露的旧 `runtime/` 布局缺陷已修复（PR #54 `99541d9`，新增 fail-closed layout 断言）；未授权发布尝试被拒（run 46644210255） | 未发布 Provider 2.0.0 Release；G0-06 MISSING；发布需设置 `PROVIDER_RELEASE_APPROVED` |
| Source Bundle（SR-031） | 发布工具 + 候选锁 + interim Schema-only `/2` bridge + 发布就绪资料 + **guarded release pipeline**（main `e9a5bf9`） | 真实源快照 commit `dc83ccbf` + 四文件 blob/字节数核验；`--release` fail-closed；3GPP 原件未入库；bridge 把 bundle 派生成 Schema-only `/2` 包；本机真实 3GPP bundle 端到端 PASS；CI synthetic 真实执行；guarded release dry-run success（run 46641804812）且授权尝试被 fail-closed 拒绝（run 46641870878，`CA_OPENAMSM_READ_TOKEN` 缺失） | 源锁未签认、锁格式仍提案、未发布 Bundle → AC-013-07 的 07a/07b/07g 仍 BLOCKED；发布需 Owner 签认 + `CA_OPENAMSM_READ_TOKEN` + `SR031_RELEASE_APPROVED` |
| 跨生产者 `/2` 联合消费（Compiler） | 已实现并在 CI 真实执行：一个 Skill 同时消费 **Publisher 原生 `/2` 包**与 **SR-031 interim Schema-only bridge**（外部 OpenAPI 3.0 requestSchema root），一次 Build/Verify 通过；**发布形态 Compiler 二进制**亦已跨资产验证（§2.2） | `tests/provider/TestCrossProducerAPIConsumptionLoop`；本机真实 Publisher 包 + 真实 3GPP bundle PASS；CI 用两个 pinned synthetic 包真实执行；released-binary 跨资产 `check/inspect/build/verify` 全 success | 仅证明 consumable，不是 Provider 2.0.0 / SR-031 产品验收；AC 不升级 |
| Compiler → Runtime `/2` Artifact handoff | 已实现且**发布二进制可逐字节复现** Runtime 所消费的 fixture（§2.3） | Compiler CI：go test + `compiler-api2-artifact-handoff` 上传（provenance 固定 `COMPILER_COMMIT`）；Runtime CI：consumer-gate（linux/windows）+ `handoff-drift`（`RUNTIME_HANDOFF_FIXTURE_MATCHES_COMPILER_OUTPUT`）；发布二进制重建 artifact 4/4 文件与 fixture Git blob SHA-256 一致 | 输入包为 pinned synthetic（TEST_FIXTURE_ONLY）；不是 Compiler Golden、不是 Runtime 产品验收、AC 不升级 |
| Runtime `/2` 消费 | 最小 fail-closed 消费包 + gap 分析 + requestSchema 恢复 + handoff fixture + **接线方案**（main `ce919a4`） | `internal/deployment/compilerartifact` 测试 + CI consumer-gate/handoff-drift；接线方案（PLAN_ONLY）含 ArtifactResolver `/2` 分支、flag/fail-closed/回滚与测试矩阵 | RuntimeHost/ArtifactResolver 未接线；`scripts[]`/`evidenceGuarantees[]` 仅冻结 additive wire 形状，执行语义不在本次冻结范围；AC-013-03 产品验收仍未 PASS |
| Skill Studio `/2` | **BLOCKED_EXTERNAL_INPUT**（按 Studio 自身治理）；只读迁移清单已入仓（Studio main `9505e9f`） | Issue #308 要求正式 G0 契约输入后再迁移；只读清单 M1–M13/S1–S6 与 `docs-governance` 14/14 pass；Studio main 仍未迁移 | 需先完成 `/2` 契约正式冻结/发布授权；当前不构成"可实施" |

**结论**：`/2` 的"生产端（Compiler/Publisher）→ 源资产（SR-031，未发布）→ 消费端（Runtime，未接线）→ Studio（未迁移）"在**证据层面**已高度收敛（三条受保护发布路径 fail-closed 且 dry-run 可执行、发布资产独立复核、发布二进制跨资产/逐字节复现），但**仍未形成完整产品闭环**；本文件不把上述任一环节写成 PASS，也不宣称发布完成。

## 5.13 最终全量验证扫描（第 30 轮，2026-12-01）

在五仓当前 main 上做一次合并后的全量复验（各仓独立 worktree，真实资产/真实门禁）：

| 仓 | main | 验证命令/范围 | 结果 |
|---|---|---|---|
| ca-skill-compiler | `e7586ab` | 真实资产全量 `go test ./... -count=1`（OWNER_MAS 真实包 + 旧 v1alpha1 candidate + 原生 `/2` 包 + SR-031 synthetic bridge） | 全部包 PASS（含 tests/owner、tests/provider 三组、tests/runtime/interop/golden） |
| ca-skill-compiler | `e7586ab` | `go vet ./...`；`GOOS=js GOARCH=wasm go build ./cmd/skillc2-wasm` | vet clean；WASM build 成功 |
| ca-client-tools | `99541d9` | 全仓 `go test ./... -count=1`（`CA_SKILLC2` = compiler main 构建的 skillc2） | 全部包 ok |
| ca-client-tools | `99541d9` | `go vet ./...`；`go build ./...`；`generate`+`verify` `--version 2.0.0-rc.1` | vet/build clean；generate/verify exit 0 |
| ca-runtime | `7b0520e` | `go test ./internal/deployment/compilerartifact -count=1`；`go vet` | ok；vet clean（full-repo 仍因私有 `nodus` 依赖 NOT_RUN，CI 同口径） |
| ca-skills | `e9a5bf9` | `verify.py`、`verify_docs.py`、Wait/Ingress manifest、`verify_sr031_source_bundle.py`、sr-031 单测、publisher/docs 单测 | SOURCE_HYGIENE_PASS、DOC_STRUCTURE_PASS、两个 manifest PASS、SR-031 结构 gate PASS（audited byte-compare 按设计 NOT_RUN）、47 tests OK（1 skip）、其余单测 OK |
| ca-skill-studio-demo | `9505e9f` | `npm ci` 后 `node --test tests/{docs-governance,interface-package-zip,interface-package-explorer}.test.mjs` | 23/23 pass（首次在无 `node_modules` 的新 worktree 中运行报 `ERR_MODULE_NOT_FOUND: yaml`，属环境未安装，不是缺陷；安装依赖后通过） |

结论：五个仓的当前 main 在真实资产/依赖下均可复现全绿或按设计 NOT_RUN；不改变任何 AC/Release 状态。

## 6. 明确不声称

- 不声称 SR-013 / SR-029 READY 或 APPROVE；只达到 **READY_FOR_FINAL_TARGETED_INDEPENDENT_REVIEW**。这是 Compiler 实施证据入口，不是 SR-013 / SR-029 的独立 SR 设计门禁，也不改变任何 SR 状态。
- 不声称 Compiler 3.0.0 已发布、G0 PASS 或产品合格。
- 不声称 G0-06 / G0-07 有任何进展。
- 不把 TEST_FIXTURE_ONLY 派生 manifest、本地 Owner 测试或本地 Python 互操作写成 CI 通过；CI 已实际执行的部分只按运行记录引用。
- 不声称 Provider 私有/未发布资产已消费。
- 不声称 Script Registry 输入 Schema 绑定或依赖 Package 的 Schema 关键字级验证已实现；二者在 `validationScope.notValidated` 中声明。
- 不声称 Predicate Evidence 的 guarantee 归属 / Owner 链接已解析；`predicate-evidence-guarantee-link` 在 `notValidated` 中声明。
- 不在独立复评确认前把 AC-013-02 记为 PASS；第三轮复评后已下调为 PARTIAL。
- 不声称 Artifact /2 已冻结或 `contextBindings[]` 已定稿。
- 不把 §5.9 的外部 OAS3 requestSchema 别名与 07d CEL 输入类型推导写成 AC-013-06 PASS 或 AC-013-07 PASS：正式 SR-031 Source Bundle 与正式 Golden 仍未完成。

## 7. 历史复评请求与最终定向复评

### 7.1 第七轮历史复评请求（已完成；仅供追溯，不作为当前待办）

1. 第七轮新增 `TestRuntimeRejectsDuplicateContextBinding` 的 dialect 子例；pointer / path / dialect / identical 四类重复 Context 负例已补齐并通过验证。
2. Next PR #176 第六轮 P2（SR-004 发布状态、SR 总索引轮次、SR-013 对 EC02 的引用及 PR 描述）已整改并经第七轮复核。
3. R5-P1-01 与 R4-P1-01～03、P1-10～P1-13、P2-10/11/13 的关闭状态已按对应轮次证据复核；第七轮未发现新增 P1。
4. `tests/runtime` 作为 Compiler consumer 复核证据的边界已明确；ca-runtime 真实集成仍未执行，不将前者冒充后者。
5. 24 项 Golden 仍按 12 PASS / 5 NOT_APPLICABLE_HOST / 7 BLOCKED_SR031 分类；Owner 私有包仍为 `SKIPPED / NOT_RUN`。

### 7.2 当前最终定向复评范围

1. 确认 §3 的 AC-013-02 当前状态已同步第六、七轮独立复评：Runtime 重复输入 P1 已关闭；AC 仍为 PARTIAL，未满足项仅按实际未实现边界记录。
2. 确认 §7.1 的历史请求已归档，不再被误读为当前待办。
3. 确认 Compiler 实施证据入口不改变 SR-013 / SR-029 的独立设计评审状态。
4. 保持 `tests/runtime` 与 ca-runtime 真实集成的证据边界、Golden 12/5/7 分类及 Owner `NOT_RUN` 状态。
5. 不将 Artifact `/2`、`contextBindings[]`、Compiler 3.0.0 或相关 Provider / Package 的未冻结、未验收、未发布状态升级。

### 7.3 第八轮定向复评范围（Issue #64 实施切片）

1. 作者语法：`requestSchema` 纯 `$ref` 别名 `<alias>::<exportId>` 是否可作为 CA-SL 1.6.0 §12.1 下的 Compiler-owned 拼写（本文与 `contracts/2/README.md` 均标注为待确认，未冻结）。
2. Link pass 边界：alias 声明、精确 export、openapi-3.0 dialect、`#/components/schemas/...` Pointer、pinned snapshot 文件闭包、重复 pinned alias 是否全部 fail-closed，且是否遗漏正向可达闭包。
3. Artifact 表达：`rootDialect=openapi-3.0` + `rootLocation` + `resources[]` 是否足以让 Host 离线复原，且原 OAS3 bytes 不进入 outputFiles / compiledFiles。
4. Runtime 边界：`RecoverRequestSchemaRoots` 的身份 tuple 与 pointer/dialect 复核对 AC-013-03 consumer 语义是否自洽。
5. 07d 类型推导：`anyOf`/`oneOf` 交集规则（全部分支声明 + 同类型 + 全部 required 才无条件可读）、`allOf` 组合（required 并集 / nullable 交集）、nullable 三态复用 G.4 wrapper、optional `has()` 守卫、跨分支类型冲突与递归 Schema 的 fail-closed 边界。
6. 管线一致性：snapshot-less `Check` 报边界、Build 与 `CheckRequest`（`skillc2 check`）在 pinned snapshot 下类型化，是否满足"不近似类型化且不产生部分 Artifact"。
7. 状态口径：AC-013-06 保持 PARTIAL、AC-013-07 保持 BLOCKED/NOT_RUN（07d/07h 已实现，但 07a/07b/07g 与正式 Golden 仍未完成），不得因实现或 CI PASS 升级状态。

## 8. 修订记录

| 日期 | 修改前 Head | 章节 | 修改内容 | 原因 |
|---|---|---|---|---|
| 2026-12-01 | `2edf723c554211c712c7c54d9cc2c92334ea50ef` | §3、§7、§8 | 将 AC-013-02 当前状态同步至第六、七轮独立复评结论；明确 Runtime P1 已关闭而 AC 仍 PARTIAL 的未实现原因；将第七轮复评请求归档为历史记录并列出最终定向复评范围 | 最终定向复评发现活动 AC 表与后续评审记录时点不一致，且已完成请求仍显示为当前待办 |
| 2026-12-01 | `f14ab48` | §1、§3、§5、§5.9、§6、§8 | 新增 §5.9 外部 OAS3 requestSchema 根别名实施切片（Issue #64）：作者语法、Link pass、OAS 3.0 闭包校验、Artifact dialect closure、Runtime `RecoverRequestSchemaRoots`、CEL 输入边界；同步 AC-013-06 / AC-013-07 状态与快照表 | 上一快照只覆盖 Host Context，Issue #64 的 requestSchema 外部引用未实施；本轮实施后必须按实际完成边界记录，且不得升级为 AC PASS |
| 2026-12-01 | `a936398` | §3、§5、§5.9、§6、§7.3 | 落地 SR-013 07d/07h：外部 OAS 3.0 输入型 `when` 的类型推导（组合交集/并集、optional 守卫、nullable 三态）、`CheckRequest` 快照感知 check、Go→Python 与 Chromium parity 证据；同步 AC 行、门槛表与复评范围 | 上一快照把 07d 记为未实现并 fail-closed；实现后按实际边界更新，同时不把 07a/07b/07g 与正式 Golden 的缺失写成 PASS |
| 2026-12-01 | `0100f96` | §5.9 | 自评审补强：`anyOf`/`oneOf` 旁挂 sibling 属性按 AND 合并、WASM `skillc2Check` 改用 `CheckRequest` 使 `check` 跨宿主一致、`TARGET_MISSING` 口径与 Build 对齐，并把 `check` parity 写入证据 | 复评前消除组合语义与跨宿主 check 分歧，避免评审发现实现内不一致 |
| 2026-12-01 | `22f46fe` | §5.9 | 第二轮自评审：nullable 组合节点 / required-nullable / 对象与嵌套数组用例补齐、CEL 保留字属性名在 link 期拒绝、外部 OAS3 Artifact Verify 篡改矩阵（4 类） | 覆盖 07d 的类型化边界与 Build/Verify 反向，降低复评发现语义空洞的概率 |
| 2026-12-01 | `f19d724` | §3、§5、§5.9 | 同步 AC-013-04 与门槛表：外部 OAS3 根/输入型 when 的 Build/Verify 正反向已执行（TEST_FIXTURE_ONLY）；正式 SR-031 OAS3 Golden 与 Provider 仍 BLOCKED | 实现与证据落地后不得继续写"OAS3 用例 BLOCKED"，但也不得把 fixture 证据写成正式 Golden |
| 2026-12-01 | `76303b9` | §5.9 | 补多依赖/多 Skill 合并证据：外部 OAS3 closure 与 Capability / Host Context closure 合并、按 alias 去重与身份冲突 fail-closed；两个 Skill 共享同一外部依赖时的 closure 与 when 作用域 | 07g 的离线 Build/Verify 切片需要证明新的外部 closure 与既有 closure 合并路径无回归 |
| 2026-12-01 | `7cc4a89` | §2.1 | 新增 EC02 §10 一致性审计表：逐条对照 link 算法、诊断、Artifact 字段、失败行为与不变量，并补齐唯一缺失单测的 `CAPABILITY_AMBIGUOUS` | 为独立复评提供中央设计到实现的逐条映射，避免"CI PASS 即设计一致"的误读 |
| 2026-12-01 | `043475f` | §5.9 | 新增 `FuzzExternalOAS3WhenTyping` 模糊测试：45s / 30,851 execs 无 crash，覆盖随机 Schema bytes 与 when 表达式下的无 panic、无部分 Artifact 与字节确定性 | 07d 类型推导接收不可信 pinned Schema 字节，需证明畸形输入只 fail-closed 而不崩溃 |
| 2026-12-01 | `ceb681b` | §3 | AC-013-02 行同步 PR #65 状态：Script Registry 输入绑定与 Predicate Evidence guarantee 归属已实现、待独立复评；明确本分支基于 main 未包含该实现，`notValidated` 在 #65 合并后需移入 validatedPasses | 避免复评把"本分支未包含"误读为"实现仍不存在"，同时不把 #65 的实现写成已合并或 AC PASS |
| 2026-12-01 | `23bf335` | §3、§5、§5.10 | 新增 §5.10 Owner 1.6.0 门禁复现性审计：pinned 资产下 `tests/owner` 在 main/#65/#66/合并树上均 FAIL（`arguments: {}` vs required Callable inputs）；AC-029-10 与 Owner 门槛改为 NOT_REPRODUCED，待复评决定修正 fixture 或参数语义 | 既有文档"本地 PASS"不可复现，且 CI Owner 门禁 NOT_RUN 掩盖了该缺口；必须如实记录而不是继续沿用旧 PASS |
| 2026-12-01 | `bfe3407` | §5.10 | 补记修复跟踪：CA-SL 1.6.0 §5.3/§6.2 已明确 arguments 必须匹配目标 Callable Input Schema，故修正 fixture 是唯一符合冻结规范的修法；独立修复 PR #67 已在 pinned 资产下复测 PASS，待复评合入后恢复"本地 PASS"表述 | 修复已存在时必须让证据文档指向它，避免复评误以为缺口仍待决定方案 |
| 2026-12-01 | 第九轮（合并后） | DeepSeek Harness（lead） | 文档头、§1、§1.2、§3、§4、§5、§5.11、修订记录 | 记录 #67/#69/#65/#66/#68 串行合并（main `0edefe7`）、独立复评留痕与 0 P1 结论、合并后本机真实 Owner/Provider 门禁 PASS、三 workflow CI success；AC-029-10 由 NOT_REPRODUCED 更正为本机真实资产 PASS（CI NOT_RUN）；AC 状态不升级，发布未授权 | 关闭联合复评的 3 个 P2 文档项并固定合并证据时点；防止把合并/CI 写成 AC PASS | Compiler #65/#66/#67/#68/#69；Issue #62；§1.2 |
| 2026-12-01 | 第十轮（跨仓） | DeepSeek Harness（lead） | §1、§5、§5.12、修订记录 | 记录跨仓并行落地：Publisher `/2` 原生输出（ca-client-tools #49 `a9d4fde`）、SR-031 Source Bundle 工具/候选锁（ca-skills #92 `8bae7fb`）、Runtime `/2` 最小消费包（ca-runtime #178 `0a880e7`）；Publisher 门槛由 BLOCKED 更正为 IMPLEMENTED CANDIDATE（仍未发布/未验收）；新增 §5.12 闭环状态表 | 把真实进展写入证据矩阵，同时保持 Release/Tag、Provider 2.0.0、AC-013-03/07 的阻塞状态 | Issue #62；ca-client-tools#45；ca-skills#92；ca-runtime#178 |
| 2026-12-01 | 第十一轮（真实跨仓门禁） | DeepSeek Harness（lead） | §5、§5.12、修订记录 | 把 Publisher `/2` 与 Compiler 的消费关系从"单侧候选"升级为双向真实跨仓 CI 门禁：Publisher CI 检出 pinned Compiler `996b536` 构建 `skillc2` 执行 `/2` 链接；Compiler CI 检出 pinned Publisher `a9d4fde` 生成 native `/2` 包并新增 `TestRealPublisherInterfacePackage` 消费（真实 manifest，非派生） | 消除"CI 无法验证跨仓 `/2` 消费"的缺口；仍不升级 Provider 2.0.0/G0-06/任何 AC | ca-client-tools #49/#50；Issue #62；tests/provider |
| 2026-12-01 | 第十二轮（Studio 状态 + 双向门禁基线） | DeepSeek Harness（lead） | §1、§5.12、修订记录 | 把 Skill Studio 行由"未开始"更正为 **BLOCKED_EXTERNAL_INPUT（按 Studio Issue #308 自身治理等待正式 G0 契约）**，并记录其当前基线仍为 v1alpha5/v2.0.2；跨仓基线更新为已合并的双向真实 CI 门禁（Publisher `b3314ad` / Compiler `a7c6a84`） | 让闭环状态表反映真实治理阻塞而非"未开始"，避免误派未冻结契约的 Studio 集成工作 | ca-skill-studio-demo#308；ca-client-tools#50；Compiler #72；Issue #62 |
| 2026-12-01 | 第十三轮（SR-031 interim bridge） | DeepSeek Harness（lead） | §5.12、修订记录 | 记录 SR-031 → Compiler `/2` 的 interim Schema-only bridge：ca-skills 实现（#93 `7d257af`）+ 同目录-ref synthetic fixture（#94 `3bfaa38`）；本机真实 3GPP bundle 经 bridge 后由 Compiler check/build/verify PASS，CI 以 synthetic fixture 真实执行；AC-013-06/07 状态不升级 | 为 07a/07b/07g 提供 interim 消费路径与可执行证据，同时不冻结 wire format、不宣称 SR-031 发布 | ca-skills #93/#94；Issue #62；tests/provider |
| 2026-12-01 | 第十四轮（跨生产者循环） | DeepSeek Harness（lead） | §5.12、修订记录 | 新增 Compiler 跨生产者 `/2` 联合消费门禁：单 Skill 同时使用 Publisher 原生 `/2` 包与 SR-031 interim bridge（外部 OAS3 根）；本机真实 Publisher + 真实 3GPP bundle 通过，CI 用 pinned synthetic 双包真实执行 | 把「Publisher + Source Bundle 同一 Skill 消费」变成可执行证据；仍不升级任何 AC | Compiler #75；ca-client-tools #49；ca-skills #93/#94；Issue #62 |
| 2026-12-01 | 第十五轮（Compiler→Runtime handoff） | DeepSeek Harness（lead） | §5.12、修订记录 | 跨生产者 `/2` 门禁增加 `ARTIFACT_HANDOFF_DIR` 确定性 artifact+provenance 输出并由 CI 上传；Runtime 侧新增消费该真实 Compiler `/2` 产物的 fixture 门禁（Context + requestSchema 恢复） | 把 Compiler→Runtime 的 `/2` handoff 变成可执行、可复现证据；仍不升级 AC-013-03，输入为 synthetic fixture | Compiler #76；ca-runtime #181；Issue #62 |
| 2026-12-01 | 第十七轮（handoff provenance 固定 + drift guard 位置更正） | DeepSeek Harness（lead） | §5.12、修订记录 | handoff provenance 增加 `COMPILER_COMMIT` 固定产出契约 commit（CI 固定值而非 PR head），使 Runtime drift guard 字节比较确定；§5.12 更正为 drift guard 位于 Runtime CI（`ca-runtime` 私有，Compiler #77 因此关闭），并记录 CI 日志证据 | 关闭上一轮自评 P2（provenance 无 commit；drift guard 位置不可行），保持 handoff 可复现 | Compiler #78；ca-runtime #182/#183；Issue #62 |
| 2026-12-01 | 第十九轮（AC-013-03 冻结输入） | DeepSeek Harness（lead） | §1-§3 引用、修订记录 | 新增 AC-013-03 字段冻结评审输入包（A 组建议冻结：contextBindings/requestSchema；B 组保留 additive：scripts/evidenceGuarantees），含字段形状、双侧实现证据、待裁决问题与冻结完成判定 | 把分散在 PR/Issue 的冻结材料固定成可复核输入，便于总控/独立复评裁决；不构成冻结或批准 | Issue #62；Next SR-013 §2/§5.5；contracts/2 |
| 2026-12-01 | 第二十轮（发布授权材料） | DeepSeek Harness（lead） | §5.12、修订记录 | Compiler 3.0.0 / Provider 2.0.0 / SR-031 发布就绪资料入仓；新鲜检出发现并修复 ca-skills pinned /2 schema 的 CRLF/blob 跨平台缺陷（PR #96 `ccf60aa`） | 把发布前置条件与证据固定成可复核文档；修复会制造本地虚假失败的跨平台问题 | Compiler #80；ca-client-tools #51；ca-skills #95/#96；Issue #62 |
| 2026-12-01 | 第二十一轮（冻结后实施输入） | DeepSeek Harness（lead） | §5.12、修订记录 | Studio 1.6.0//2 只读迁移清单（#310 `9505e9f`）+ Runtime /2 接线方案（ca-runtime #184 `ce919a4`）入仓；Next Issue #95 留协调评论 | 固定冻结后可立即执行的实施输入，同时不越权启动迁移 | Studio #310；ca-runtime #184；ca-agent-next#95；Issue #62 |
| 2026-12-01 | 第二十二轮（guarded release 流水线） | DeepSeek Harness（lead） | §5.12、修订记录 | Compiler 3.0.0 受保护发布流水线入仓（#81 `732c1bd`）：FROZEN 前拒绝发布、dry_run 默认、四平台确定性构建/WASM/contracts/资产级 SHA256SUMS | 把发布从文档步骤变成 fail-closed 可执行路径 | Compiler #81；Issue #62 |
| 2026-12-01 | 第二十三轮（fail-closed 真实验证） | DeepSeek Harness（lead） | §5.12、修订记录 | Compiler dry-run 真实 success（run 46641006536；artifact 41,359,927 B）+ 授权尝试被拒（46641062434）；SR-031 guarded release 入仓（ca-skills #97 `6552a79`）+ dry-run success（46641804812）/拒绝（46641870878）；运营配置项与证据写入 readiness（#98 `e9a5bf9`） | 在真实 GitHub Actions 上证明授权前无法发布 | Compiler #81；ca-skills #97/#98；Issue #62 |
| 2026-12-01 | 第二十四轮（Provider 授权门禁） | DeepSeek Harness（lead） | §5.12、修订记录 | Provider release 授权门禁入仓（ca-client-tools #52 `c3c9667`）：tag push 需 `PROVIDER_RELEASE_APPROVED`；未授权尝试被拒（run 46644210255） | 使三个可发布生产者的发布路径全部 fail-closed 且经真实 CI 验证 | ca-client-tools #52；Issue #62 |
| 2026-12-01 | 第二十五轮（dry-run 缺陷修复 + 闭环矩阵） | DeepSeek Harness（lead） | §5.12、修订记录 | Provider release dry-run 首次失败暴露旧 `runtime/` 布局假设，修复（#54 `99541d9`：移除过期 copy/diff + fail-closed layout 断言 + 文档）；重新 dry-run success（46648768409）；闭环矩阵入仓（#82 `5d72cfc`） | 避免真实 v2.0.0 发布在打包阶段失败；把完成标准逐条映射到证据 | ca-client-tools #54；Compiler #82；Issue #62 |
| 2026-12-01 | 第二十六轮（资产独立复核） | DeepSeek Harness（lead） | §5.12、修订记录 | 两条 dry-run artifact 独立脚本复核（SHA256SUMS 覆盖/哈希、0 digest、精确 layout、跨归档 interface 字节一致、runtime-bindings v2 $ref 可解析）→ RESULT: PASS；写入闭环矩阵 §2.1（#83 `8ca5e62`） | 不信任 workflow 输出的发布资产证据 | Compiler #83；Issue #62 |
| 2026-12-01 | 第二十七轮（发布二进制跨资产 E2E） | DeepSeek Harness（lead） | §5.12、修订记录 | dry-run 发布 `skillc2` 消费 dry-run 发布 Provider `/2` 包 + SR-031 bridge：check/inspect/build/verify 全 success；产物 compiler-artifact/2 含 openapi-3.0 descriptor、无 digest；写入闭环矩阵 §2.2（#84 `41b0b0f`） | 在 CI 之外用发布形态产物验证跨资产消费 | Compiler #84；Issue #62 |
| 2026-12-01 | 第二十八轮（逐字节复现 Runtime handoff） | DeepSeek Harness（lead） | §5.12、修订记录 | 发布二进制用 fixture pinned 快照字节重建 handoff，4/4 文件与 Runtime fixture Git blob SHA-256 一致；写入闭环矩阵 §2.3（#85 `6d31737`） | 闭合发布二进制 → Runtime fixture 链路；仍不构成产品验收 | Compiler #85；ca-runtime main `ce919a4`；Issue #62 |
| 2026-12-01 | 第三十轮（最终全量验证） | DeepSeek Harness（lead） | §5.13、修订记录 | 五仓当前 main 全量复验：Compiler e7586ab（真实资产全量 PASS/vet/WASM）、Publisher 99541d9（全量/vet/build/generate+verify）、Runtime 7b0520e（consumer 包 ok/vet）、ca-skills e9a5bf9（全部结构 gate + 47 单测 OK/1 skip）、Studio 9505e9f（npm ci 后 23/23 单测） | 为收尾判断提供合并后真实环境的最终验证快照；不升级任何 AC、不表示发布 | Issue #62；各仓 main；§5.12 |
| 2026-12-02 | 第三十一轮（Gate A 整改） | DeepSeek Harness（lead） | §3、§5.12、修订记录、`ac-013-03-field-freeze-input-20261201`、`contracts/2` | 按 Gate A 独立复核八项结论整改：① Context.pointer 可选但必须等于 export pointer；② 允许同一 Schema export 被多个 Context name 复用（仅 name 唯一）；③ binding 不增加 version/publisher；④ Runtime 保持按 Skill 作用域恢复；⑤ OAS3 rootLocation 无 schemaId；⑥ OAS3 resources 为完整闭包（含 root）且非空、唯一、确定性排序，G.4 resources 可空；⑦ JSON Schema 增加 rootDialect 条件分支，Compiler/Runtime 拒绝 dialect 混用；⑧ Compiler 与 Runtime 强制 `when.resolvedRequestSchemaLocation == requestSchema.rootLocation`（无 input 引用时不得携带）。对应 Schema/C 实现/测试与冻结输入包已更新；B 组 scripts/evidenceGuarantees 仍 additive | 让 AC-013-03 语义与 Gate A 裁决一致，进入定向复核；不升级 AC、不冻结契约 | Compiler #90 `e84ff4d`；ca-runtime #186 `980ecb2`；Issue #62（Gate A 复核 `7331663874`）；contracts/2 |
| 2026-12-02 | 第三十二轮（Gate A 最终定向复核整改） | DeepSeek Harness（lead） | §3、修订记录、`ac-013-03-field-freeze-input-20261201`、`contracts/2` | 按 Gate A 最终定向复核 `7332553783` 整改 P1-01/P1-02/P2-01：OAS3 location/resource/`when.resolvedRequestSchemaLocation` 禁止出现 `schemaId` 键（presence-aware decode + manifest validator + Runtime 双侧）；OAS3 root/resource pointer 统一为 `#/components/schemas/<非空组件>[/...]`（JSON Schema、Compiler Link、Compiler manifest validator、Runtime validator/recovery）；Context pointer 显式空字符串与省略等价并允许于 JSON Schema。新增 Compiler/Runtime 正反向测试与 JSON Schema 正负例 | 修复冻结前契约一致性缺陷，进入最终定向复核；不升级 AC、不冻结契约 | Issue #62；Compiler PR；ca-runtime PR；contracts/2 |
| 2026-12-02 | 第三十三轮（Gate A R2 定向整改） | DeepSeek Harness（lead） | §3、修订记录、`ac-013-03-field-freeze-input-20261201`、`contracts/2` | 关闭第二轮复核 P1-01/P2-02/P2-03：presence scanner 改为大小写不敏感 + 大小写重复 key fail-closed 的通用 JSON 树扫描（覆盖 requestSchema/rootDialect/rootLocation/resources/when/resolvedRequestSchemaLocation/schemaId）；OAS3 pointer 增加严格 RFC 6901 转义规则（~0/~1 合法，~2/尾部~ 拒绝，~01 解码为字面量 ~1）并同步 JSON Schema、Link、manifest validator、Runtime validator/recovery；Context pointer JSON Schema 与 validator 对齐（absent/empty 合法、非法转义拒绝）。新增 Compiler/Runtime 大小写绕过、重复 key、转义矩阵与 Context absent/empty 分离测试 | 让 Gate A 达到第三轮独立复核条件；不升级 AC、不冻结契约 | Issue #62；Compiler PR #92；ca-runtime PR #187；contracts/2 |
| 2026-12-02 | 第三十四轮（Gate A R3 Unicode 折叠重复 key） | DeepSeek Harness（lead） | §3、修订记录、`ac-013-03-field-freeze-input-20261201`、`contracts/2` | 关闭第三轮复核 P1-01：presence scanner 的重复 key 检测由 `strings.ToLower` map 改为逐 key `strings.EqualFold` 两两比较，使用与 Go JSON 字段匹配一致的 Unicode Simple Case Folding 语义（U+017F `ſ` 与 `s` 视为相同），检测在原始 JSON token 树阶段、任何 struct/map 转换之前完成，检测到即 fail-closed。新增攻击用例（`requeſtSchema` 与 `requestSchema` 同对象嵌套重复）、`ſkills`/`skills`、ASCII 大小写、rootLocation 变体、不同对象同 key 不误判、真实 handoff fixture Unicode 注入等正反测试；Compiler 与 Runtime 语义一致 | 消除 Unicode Simple Fold 绕过；不升级 AC、不冻结契约 | Issue #62；Compiler PR #92；ca-runtime PR #187；contracts/2 |
