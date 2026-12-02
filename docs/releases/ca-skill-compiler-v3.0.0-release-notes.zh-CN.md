# CA Skill Compiler 3.0.0 — 正式发布说明（Release Notes / API `/2`）

> 文档类型：**正式 Release Notes**（供发布授权通过后直接用于 GitHub Release 的发布说明文本）。
> 发布状态：**CONTRACT_FROZEN / NOT_RELEASED / RELEASE_NOT_AUTHORIZED**（截至本文最后更新 2026-12-02）。
> 本文不创建 Tag、不创建 Release、不触发发布；发布动作只能由受保护的发布流水线在独立授权后执行（见 [发布就绪资料 §4](ca-skill-compiler-v3.0.0-readiness.zh-CN.md)）。
> 状态口径：**Compiler `/2` 实现已合并 main；`contracts/2` 已正式冻结（FROZEN）；Compiler 3.0.0 产品尚未发布（NOT_RELEASED）**。三者不得互相混称。

## 1. 发布对象与版本身份

| 项 | 值 | 说明 |
|---|---|---|
| 产品版本 | **CA Skill Compiler 3.0.0** | 版本常量 [`CompilerVersion = "3.0.0"`](../../internal/api2/types.go)；契约清单 `contract-package.json.version` 与其一致 |
| API 家族 | **`/2`** | `contract-package.json.apiFamily=2`；五份契约的 `apiVersion` 均为 `/2`（见 §2） |
| 语言目标 | **CA-SL 1.6.0（`connectionagent.io/v1.6.0`）** | 仅此一项；无 `v1alpha5` / Development 兼容路径 |
| CLI 入口 | `skillc2`（`check` / `build` / `verify` / `inspect`） | Native 与 WASM 共用同一实现核心（见 §4） |
| 契约状态 | `contracts/2` **FROZEN**（Gate B，2026-12-02 生效） | 见 §2 |
| 产品发布状态 | **NOT_RELEASED / RELEASE_NOT_AUTHORIZED** | Tag `v3.0.0` 与 GitHub Release 均未创建 |

本产品线是继上一代发布 [CA Skill Compiler v2.1.0](ca-skill-compiler-v2.1.0.md)（语言 `connectionagent.io/v1alpha5`）之后的新一代 Compiler 产品线；两代产品线并存，互不替代（见 §9 升级与兼容性）。

## 2. `contracts/2` 契约族：正式冻结（FROZEN）

`contracts/2` 是 Compiler 唯一拥有的机器契约族，已于 **2026-12-02 由 Gate B 正式冻结**：

- Freeze PR：[#94](https://github.com/odango-chan/ca-skill-compiler/pull/94)，merge commit `deb3f31d4e5ccf3bb1568f4997371df40594a50a`；main 上 [`contract-package.json`](../../contracts/2/contract-package.json) 的 `status=FROZEN`。
- 冻结范围：五份 Schema、`contract-package.json`、[`README.md`](../../contracts/2/README.md)、[`PROVIDER-HANDOFF.md`](../../contracts/2/PROVIDER-HANDOFF.md) 全部内容；`version=3.0.0`、`apiFamily=2`、`languageTarget=connectionagent.io/v1.6.0` 不变；五个 `apiVersion`、五个 Schema `$id` 与字段集合均不改变。
- 冻结记录与复核输入（八文件 SHA-256）：[Gate B 冻结记录](../design/api2-contract-freeze-record-20261202.zh-CN.md)。
- B 组字段（`scripts[]` / `evidenceGuarantees[]`）仅保留 additive wire 形状进入冻结；Script 执行语义与 Evidence 业务语义不在 `/2` 与本次发布范围内。
- 机器一致性守卫：[`contract_package_test.go`](../../internal/api2/contract_package_test.go) 在清单、Schema `$id`、Go 常量不一致或出现 digest 字段时 fail-closed。

五份契约（Schema 文件逐字节来自冻结基线）：

| 契约 | `apiVersion` | Schema `$id` | Schema 文件 |
|---|---|---|---|
| BuildRequest | `connectionagent.io/compiler-build-request/2` | `urn:connectionagent:ca-skill-compiler:compiler-api:build-request:2` | [`build-request.schema.json`](../../contracts/2/build-request.schema.json) |
| BuildResult | `connectionagent.io/compiler-build-result/2` | `urn:connectionagent:ca-skill-compiler:compiler-api:build-result:2` | [`build-result.schema.json`](../../contracts/2/build-result.schema.json) |
| DependencyInspection | `connectionagent.io/compiler-dependency-inspection/2` | `urn:connectionagent:ca-skill-compiler:compiler-api:dependency-inspection:2` | [`dependency-inspection.schema.json`](../../contracts/2/dependency-inspection.schema.json) |
| Runtime Artifact Manifest | `connectionagent.io/compiler-artifact/2` | `urn:connectionagent:ca-skill-compiler:compiler-api:artifact-manifest:2` | [`artifact-manifest.schema.json`](../../contracts/2/artifact-manifest.schema.json) |
| Interface Package（依赖输入） | `connectionagent.io/interface-package/2` | `urn:connectionagent:ca-skill-compiler:compiler-api:interface-package:2` | [`interface-package.schema.json`](../../contracts/2/interface-package.schema.json) |

契约族机器可读清单是 [`contract-package.json`](../../contracts/2/contract-package.json)（`packageId=urn:connectionagent:ca-skill-compiler:compiler-api`）。契约族刻意**不定义** `sha256`、digest、checksum、signature 或 trust registry：依赖身份是逻辑元组 `(dependencyId, stablePackageId, version, publisher.id, publisher.kind, languageTarget)` 加调用方提供的不可变快照字节（SR-013 §5.3 设计决定，见 [契约 README「No digest, no signature」](../../contracts/2/README.md)）。

**边界声明：`FROZEN` 是契约冻结，不是 Compiler 3.0.0 发布，不是 Provider / Runtime / Studio 产品资格，也不改变任何 AC 状态。**

## 3. Compiler 核心功能与实现范围

Compiler 3.0.0 已实现并合并 main 的核心能力（单一实现核心 [`internal/sl16`](../../internal/sl16) + [`internal/api2`](../../internal/api2)，Native CLI 与 WASM 共用，无第二实现）：

- **严格准入**：所有 `/2` 对象 `additionalProperties: false`；拒绝 JSON `null`、未知字段、大小写不敏感重复 key 与非规范形态；`apiVersion` / `languageTarget` 不匹配一律 fail-closed（无版本分发、无别名、无迁移路径）。
- **静态 Check / Build / Verify**：`BuildRequest` 解码 → 静态准入 → `when` 检查（AST）与类型检查 → Capability / Callable / Schema 链接 → 生成确定性 `/2` Artifact；`verify` 按同一请求重建并逐文件字节比对，拒绝旧 Artifact API 版本与缺失/多余/变更文件。
- **依赖模型**：作者只写 alias 与 stable package id；`resolvedDependencies[]` 钉死快照；逐字节核对依赖身份元组、`files[]` 闭合（缺失 `DEPENDENCY_FILE_MISSING`、多余 `DEPENDENCY_FILE_UNEXPECTED`）；只接受 `kind=interface-package`（Schema-only Interface Package 合法，零 Capability / 零 Callable 导出不算空包）。
- **Context 依赖**：`Contract.contexts` 以 `<alias>::<schemaId>` 绑定 Schema 导出，`contextBindings[]` 记录核对结果（Gate A 八项裁决语义，含 pointer 规则）。
- **Script Registry（additive）**：`scripts/manifest.yaml` 结构/入口/用途/局部 G.4 闭合校验，`operation.script`→`transform`、Predicate `evaluator.type=script`→`predicate` 绑定；仅被引用条目进入 Artifact（`scripts[]` additive 字段）。
- **Predicate Evidence（additive）**：`evidence.requires` 到唯一 `evidenceGuarantee` 导出的身份归属链接（`evidenceGuarantees[]` / `dependencyClosure[].evidenceGuaranteeExports[]` additive 字段）。
- **外部 OpenAPI 3.0 requestSchema 根**：`<alias>::<exportId>` 单 `$ref` 别名（对 `/2` 规范化）；OAS 3.0 闭包校验、受限 RFC 6901 pointer、`oas3-when-input-typing` 输入类型推导；原文永不复制/改写，Artifact 记录 `dependencyId + sourceFile + pointer`。
- **Request Schema lowering**：从校验后的局部 G.4 闭合生成 proto2 输入描述符（`[T,"null"]` 唯一 union、optional array presence wrapper、nullable oneof wrapper 等，规则见[契约 README](../../contracts/2/README.md)）。
- **DependencyInspection**：`/2` 公共能力，区分 Capability roots 与 schema-only closure，由 [`internal/sl16/inspect.go`](../../internal/sl16/inspect.go) 产生并接入 `skillc2 inspect`。
- **确定性产物**：Artifact 内容确定性（发布形态二进制重建与 Runtime fixture 逐字节一致，见[闭环状态矩阵 §2.3](../design/api2-closure-status-20261201.zh-CN.md)）；Artifact 全树无 digest 字段。
- **消费侧对称恢复（供 Runtime 复用）**：[`internal/sl16/consume.go`](../../internal/sl16/consume.go) 提供 `RecoverContextBindings` / `RecoverRequestSchemaRoots`，用 Artifact 字节 + pinned 快照复核依赖身份元组、导出身份与 pointer 并还原根节点；Runtime 消费该包完成 `handoff-drift` 守卫。

## 4. Build / Inspect / Verify 能力

`skillc2` CLI（[`cmd/skillc2/main.go`](../../cmd/skillc2/main.go)）暴露四个子命令；WASM 入口 [`cmd/skillc2-wasm`](../../cmd/skillc2-wasm)（`skillc2Check` / `skillc2Build` / `skillc2Verify` / `skillc2Inspect`）暴露同一核心，无 Native-only 能力：

| 命令 | 输入 | 输出 | 说明 |
|---|---|---|---|
| `skillc2 check --request <file>` | BuildRequest `/2`（可含 resolved 依赖快照） | BuildResult `/2`（diagnostics） | 静态准入 + 快照感知链接与 `when` 输入类型检查 |
| `skillc2 build --request <file> --out <dir>` | BuildRequest `/2` | `/2` Artifact 目录 | 生成 `manifest.json`（`compiler-artifact/2`，generator `ca-skill-compiler 3.0.0`）与 compiled 文件树 |
| `skillc2 verify --request <file> --artifact <dir>` | BuildRequest `/2` + Artifact | BuildResult `/2` | 按请求重建 Artifact 并逐文件字节比对复核 |
| `skillc2 inspect --request <file>` | BuildRequest `/2` | DependencyInspection `/2` | 依赖投影检查（Capability roots / schema-only closure） |

诊断 `code` 是稳定的 UPPER_SNAKE_CASE 字符串、开放集合：消费方按其处理的 code 分支，未知 code fail-closed；Publisher 常见码表见 [`PROVIDER-HANDOFF.md` §5](../../contracts/2/PROVIDER-HANDOFF.md)。

Native ↔ WASM 一致性由真实 Chromium harness 验证：比较 `BuildResult`/Artifact 字节与 `DependencyInspection` 投影（`scripts/chromium-api2.mjs`，CI 门禁见 §10），不存在 Native-only 的检查宽限。

## 5. 发布资产清单（与发布流水线一一对应）

发布流水线 [`.github/workflows/compiler-3.0.0-release.yml`](../../.github/workflows/compiler-3.0.0-release.yml)（fail-closed）在 Tag `v3.0.0` push 或手动触发时构建以下资产。下表资产名称**逐字符取自该 Workflow**（`<tag>` 解析为 `v3.0.0`；构建参数 `CGO_ENABLED=0`、`-trimpath -buildvcs=false`、Go `1.27.4`）：

| # | 资产名（Tag `v3.0.0` 时） | 类型 | 产出步骤 |
|---|---|---|---|
| 1 | `skillc2_v3.0.0_linux_amd64` | Native 二进制 | Build native skillc2 binaries (deterministic) |
| 2 | `skillc2_v3.0.0_linux_arm64` | Native 二进制 | 同上 |
| 3 | `skillc2_v3.0.0_darwin_arm64` | Native 二进制 | 同上 |
| 4 | `skillc2_v3.0.0_windows_amd64.exe` | Native 二进制 | 同上 |
| 5 | `skillc2-v3.0.0.wasm` | WASM 模块 | Build skillc2 WASM worker assets |
| 6 | `wasm_exec-v3.0.0.js` | WASM Go runtime 胶水 | 同上（取自 Go 1.27.4 GOROOT） |
| 7 | `ca-skill-compiler-contracts-2-v3.0.0.zip` | 契约 Package | Package the `/2` contract family |
| 8 | `SHA256SUMS` | 资产级校验和 | Generate asset-level SHA256SUMS |

补充口径：

- 每个原生二进制在流水线内**双构建 + `cmp` 字节一致**（确定性校验），失败即中止。
- `SHA256SUMS` 为**资产级**校验和文件，仅覆盖 dist 中除其自身外的全部 **7 个**发布资产（dry-run 独立复核证实逐项哈希匹配），用于下载后的完整性核对；它**不是** Artifact / Interface Package 的内容摘要机制——契约 JSON 与 `/2` Artifact 仍不得携带任何 digest/trust 字段（流水线守卫强制，违规即失败）。
- Workflow artifact 名称：`ca-skill-compiler-3.0.0-release-assets`（`actions/upload-artifact@v4`，dry-run 与正式发布均上传）。
- dry-run（`workflow_dispatch` 默认 `dry_run=true`、`confirm_release=false`）只构建/上传 artifact，不创建 Release；此时发布身份为 `v3.0.0-dry-run`，资产名相应为 `skillc2_v3.0.0-dry-run_*`、`skillc2-v3.0.0-dry-run.wasm`、`wasm_exec-v3.0.0-dry-run.js`、`ca-skill-compiler-contracts-2-v3.0.0-dry-run.zip`。**dry-run 产物不是发布。**
- 发布守卫：`contract-package.json.status != FROZEN` 时拒绝发布；contracts JSON 出现 digest/trust 字段时失败；正式发布需独立授权，发布路径以[发布就绪资料 §4](ca-skill-compiler-v3.0.0-readiness.zh-CN.md)为准。
- 历史验证：dry-run 全流程 success（run 46641006536，四平台确定性）；在 `status=FREEZE_CANDIDATE` 时的未授权发布尝试被按设计拒绝（run 46641062434）。冻结基线与更新后的发布流水线还需执行最终 dry-run。

## 6. 四平台二进制资产

| 平台 | 资产名 | 备注 |
|---|---|---|
| linux/amd64 | `skillc2_v3.0.0_linux_amd64` | CGO_ENABLED=0 静态二进制 |
| linux/arm64 | `skillc2_v3.0.0_linux_arm64` | 同上 |
| darwin/arm64 | `skillc2_v3.0.0_darwin_arm64` | Apple Silicon |
| windows/amd64 | `skillc2_v3.0.0_windows_amd64.exe` | 含 `.exe` 后缀 |

四平台均由同一 Go 1.27.4 工具链以 `-trimpath -buildvcs=false` 构建，并在流水线内逐平台完成双构建字节一致性校验。

## 7. WASM 发布资产

| 资产名 | 说明 |
|---|---|
| `skillc2-v3.0.0.wasm` | `./cmd/skillc2-wasm` 的 `GOOS=js GOARCH=wasm` 产物，暴露 `skillc2Check` / `skillc2Build` / `skillc2Verify` / `skillc2Inspect` |
| `wasm_exec-v3.0.0.js` | 与构建用 Go 版本（1.27.4）配套的 `wasm_exec.js`；必须与同 tag 的 `.wasm` 配对使用，不得与其他 Go 版本混用 |

发布形态 WASM 已在 Node 宿主中用真实 BuildRequest 功能验证：四个导出函数全部成功，Build 输出与原生二进制、Runtime fixture 逐字节一致（[闭环状态矩阵 §2.4](../design/api2-closure-status-20261201.zh-CN.md)）。该证据为 Studio 未来以 WASM 消费 `/2` 提供可行性证明，**不构成 Studio 产品接线完成**。

## 8. 契约 Package 发布资产

`ca-skill-compiler-contracts-2-v3.0.0.zip` 打包 `contracts/2` 目录（逐字节来自 Tag 提交），内容为：

| 文件 | 角色 |
|---|---|
| `contract-package.json` | 契约族机器清单（五份契约的 `apiVersion`、`$id`、`languageTarget`、`status=FROZEN`） |
| `build-request.schema.json` | 契约 1/5：BuildRequest |
| `build-result.schema.json` | 契约 2/5：BuildResult |
| `dependency-inspection.schema.json` | 契约 3/5：DependencyInspection |
| `artifact-manifest.schema.json` | 契约 4/5：Runtime Artifact Manifest |
| `interface-package.schema.json` | 契约 5/5：Interface Package（依赖输入） |
| `README.md` | 契约族说明（依赖模型、Artifact 布局、冻结语义） |
| `PROVIDER-HANDOFF.md` | Provider/Publisher `/2` 产出与迁移指南（含 v1alpha1→`/2` 逐项 delta） |

该 zip 是五份契约及其 Package 的唯一发布载体；Package 内 JSON 不含 digest/trust 字段（流水线守卫强制）。

## 9. 升级与兼容性

- **无旧版兼容路径**：`/2` 只接受 `apiVersion=connectionagent.io/*` 精确匹配与 `languageTarget=connectionagent.io/v1.6.0`；`v1alpha5`、Development `v1alpha1`、`interface-package/v1alpha1` 等旧请求在准入层 fail-closed（如 `API_VERSION_MISMATCH` / `LANGUAGE_TARGET_MISMATCH`），不存在版本分发、别名或运行时翻译。
- **与 2.x 并存**：v1alpha5 产品线（`skillc` CLI、v2.x 发布）继续独立存在；本节不构成对 2.x 的变更或退役承诺。
- **Publisher 迁移**：Publisher 必须原生产出 `interface-package/2`（不得消费端转换）；v1alpha1 → `/2` 的逐项 wire 变更表见 [`PROVIDER-HANDOFF.md` §8](../../contracts/2/PROVIDER-HANDOFF.md)。
- **依赖身份**：不引入 digest/signature/trust；身份为逻辑元组 + 调用方不可变快照字节。曾向 `files[]` 写入 `sha256` 的旧包将被作为未知字段拒绝。
- **消费前置**：消费方（Provider / Runtime / Studio）以 `skillc2 check` 零 diagnostics 为可消费判据；`Check` 通过 ≠ Provider 2.0.0 验收（G0-06 保持 MISSING）。
- **Artifact 兼容**：`/2` Artifact 的 `generator` 恒为 `ca-skill-compiler 3.0.0`；`scripts[]` / `evidenceGuarantees[]` 为 additive 字段，未来新增仍按 additive 演进，不改变已冻结字段集合。

## 10. 验证证据（发布前已执行）

历史全量验证基线为 main `bcd219c`（上一验证点 `38b9fae`），完整矩阵见[发布就绪资料 §2](ca-skill-compiler-v3.0.0-readiness.zh-CN.md)；Gate B 最终 Head（`907b9eb`）exact-head CI（2026-12-02）：Documentation integrity run `46828246828`、official input gates `46828246849`、integration acceptance `46828246843`，均 SUCCESS。要点：

| 门禁 | 状态 | 口径 |
|---|---|---|
| 全量 Go 测试（本机输入） | PASS | 本机 2026-12-01，含 `tests/owner` 使用 `TEST_FIXTURE_ONLY` 派生输入（22/22 binding、44 Schema exports）、`tests/provider` 三组、`tests/runtime` / interop / golden |
| `go vet` / Native / WASM 构建 | PASS | 本机 |
| CI official input gates | CI success；**Owner step NOT_RUN** | 官方 `ca-sl-1.6.0` 资产 digest 钉死 + 24 Golden（提交报告逐字节一致）+ Python 互操作（CPython 3.14.6 / protobuf 7.36.2）；Owner 资产在私有仓 `env-openamsm`，`OWNER_RELEASE_TOKEN` 未配置，Owner 消费步骤显式 NOT_RUN——**CI NOT_RUN 不得写成 PASS** |
| CI integration acceptance | CI success | 全量 Go/vet、Native/WASM、CLI E2E、v1alpha5 parity、API2 Chromium parity、跨仓消费与 handoff 上传 |
| 跨仓：Publisher 原生 `/2` 包消费 | 本机 + CI PASS | `TestRealPublisherInterfacePackage`（pinned ca-client-tools） |
| 跨仓：SR-031 bridge 消费 | 真实 3GPP bundle 本机 PASS；CI synthetic PASS | `TestRealSR031SchemaOnlyPackage`；CI 不再分发真实 3GPP YAML |
| 跨仓：跨生产者 loop | 本机 + CI PASS | `TestCrossProducerAPIConsumptionLoop`（同一 Skill 消费 Publisher + SR-031 bridge） |
| Compiler→Runtime handoff | 真实证据 | CI artifact `compiler-api2-artifact-handoff`（provenance 钉死 `COMPILER_COMMIT`）；Runtime `handoff-drift` PASS |
| 发布流水线 dry-run | success（未发布） | run 46641006536；未授权发布尝试按设计拒绝（run 46641062434） |
| 发布形态二进制/WASM 端到端 | PASS（CI 之外复核） | dry-run 发布资产消费 dry-run Provider `/2` 包；`check`/`inspect`/`build`/`verify` 全成功；与 Runtime fixture 逐字节一致 |

AC 真实状态（不得升级）：AC-013-01 PASS（历史隔离 PoC，不重跑）；AC-013-02 实现完成并合并、复评留痕，**非 PASS**；AC-013-03 Gate A `APPROVE_FOR_READY` + Gate B `FROZEN`，产品验收未完成；AC-013-04 PARTIAL；AC-013-05 BLOCKED（发布授权）；AC-013-06 PARTIAL；AC-013-07 BLOCKED；AC-029-05 BLOCKED（Provider 2.0.0 / G0-06）；AC-029-10 本机 `TEST_FIXTURE_ONLY` 派生测试 PASS、**Owner 正式资产消费 CI NOT_RUN**。明细见 [AC 证据矩阵](../design/compiler-3.0.0-ac-evidence-20261130.zh-CN.md)与[闭环状态矩阵 §3](../design/api2-closure-status-20261201.zh-CN.md)。

## 11. 升级与兼容性之外的已知限制和未完成事项

**发布状态类：**

- Compiler 3.0.0 **尚未发布**：无 `v3.0.0` Tag、无 GitHub Release；Tag/Release 需单独授权并经受保护流水线（`confirm_release=true`）执行。本文档本身不产生发布动作。
- 三条受保护发布流水线（Compiler / Provider / SR-031）均 fail-closed，未获发布授权。

**范围排除类（不属于本次发布）：**

- **Provider 2.0.0 不属于本次发布**：Provider 最新发布仍为 v1.2.0，2.0.0 仅 RC（`TEST_FIXTURE_ONLY`）；G0-06 MISSING、AC-029-05 BLOCKED。`/2` 包可消费 ≠ Provider 2.0.0 验收。
- **SR-031 Source Bundle 不属于本次发布**：SR-031 为 DRAFT 未发布（AC-013-07 BLOCKED）；`/2` 只有 interim Schema-only bridge 通道，OAS3 Source Bundle 依赖 `kind` 在 SR-031 发布冻结前保持缺失。
- **Runtime 产品接线未完成**：Runtime 具备 consumer 包（decode/validate/Context/requestSchema 恢复）与 wiring 方案，`RuntimeHost` / `ArtifactResolver` 的 `/2` 产品接入未实施（Gate F 未授权/未启动）；`when` / scripts / evidence 执行语义未验收。不得宣称 Runtime 接线完成。
- **Studio 未迁移**：仅只读迁移清单（M1–M13 / S1–S6，BLOCKED_EXTERNAL_INPUT）；不得宣称 Studio 消费 `/2`。

**实现残留类（冻结记录保留的 P2 / 未执行项）：**

- Runtime B 组 Evidence 主要做形状校验；Script Schema 校验弱于 Compiler。
- G.4 显式空 `schemaId`：Compiler / Runtime 接受，但 JSON Schema `minLength:1` 不接受（已记录的三层差异）。
- 部分 `maxItems` / `maxLength` 约束尚未完整实施；no-digest 负测覆盖偏窄。
- Runtime 全仓 build/vet 因私有 `nodus` 依赖未执行（consumer 测试、Ubuntu/Windows consumer-gate 与 `handoff-drift` 有成功证据）。
- Owner 门禁 CI 凭据 `OWNER_RELEASE_TOKEN` 未配置。Owner 正式资产消费 CI 为 `NOT_RUN`，正式消费资格尚无 CI 证据。本机 PASS 仅覆盖 `TEST_FIXTURE_ONLY` 派生输入。Publisher 1.6.0 尚未正式发布。Compiler 独立发布门禁没有 Owner CI 依赖。
- Script 执行契约（Host Script Runner、进程/能力模型、错误与回执语义）与 Evidence Descriptor 业务语义在 `/2` 之外，本发布不声称。

## 12. 发布执行边界与回填项

本次仅交付发布说明文本：**不合并、不创建 Tag、不发布 Release、不修改 Release Workflow**。正式发布时按[发布就绪资料 §4](ca-skill-compiler-v3.0.0-readiness.zh-CN.md) 执行，并在本节回填：

| 回填项 | 值（发布时填写） |
|---|---|
| Tag `v3.0.0` 指向的最终 main SHA | 待发布授权后回填 |
| Release 流水线 run id（exact tagged commit） | 待发布授权后回填 |
| `SHA256SUMS` 内容（7 项资产校验和，覆盖除其自身外的全部发布资产） | 待发布授权后回填 |
| 发布后复跑门禁记录（从 Tag 重建 + 重跑 §10 门禁） | 待发布授权后回填 |

## 13. 参考

- [发布就绪资料（Tag/Release 授权证据与检查清单）](ca-skill-compiler-v3.0.0-readiness.zh-CN.md)
- [Gate B 契约冻结记录](../design/api2-contract-freeze-record-20261202.zh-CN.md)
- [AC-013-03 字段冻结评审输入包](../design/ac-013-03-field-freeze-input-20261201.zh-CN.md)
- [AC 证据矩阵与移交快照](../design/compiler-3.0.0-ac-evidence-20261130.zh-CN.md)
- [消费闭环状态矩阵](../design/api2-closure-status-20261201.zh-CN.md)
- [授权决定档案](../design/api2-authorization-decision-dossier-20261201.zh-CN.md)
- 契约族：[`contracts/2`](../../contracts/2)（[清单](../../contracts/2/contract-package.json) / [README](../../contracts/2/README.md) / [Provider 移交](../../contracts/2/PROVIDER-HANDOFF.md)）
- 发布流水线：[`.github/workflows/compiler-3.0.0-release.yml`](../../.github/workflows/compiler-3.0.0-release.yml)
- 上一代发布记录：[CA Skill Compiler v2.1.0](ca-skill-compiler-v2.1.0.md)

[![](https://img.shields.io/badge/powered_by-dsh-4D6BFE?style=flat-square&logo=deepseek&logoColor=white)](https://github.com/deepseek-ai/deepseek-harness)
