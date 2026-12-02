# Compiler 3.0.0 / API `/2` 消费闭环状态矩阵（2026-12-01）

> 文档类型：**闭环状态盘点**，不是发布声明、不是 AC 批准、不是完成宣告。
> 用途：把"完成标准（Compiler、Publisher、Source Bundle、Runtime、Skill Studio 形成完整 `/2` 消费闭环）"逐条映射到**当前真实证据**与**未完成项**，供总控判断还差什么。
> 基线：Compiler main `732c1bd`、Publisher main `99541d9`、SR-031 main `e9a5bf9`、Runtime main `ce919a4`、Studio main `9505e9f`（2026-12-01 盘点）。
> 2026-12-02 收档更新：Gate A（AC-013-03 A 组字段冻结）第四轮独立复核为 `APPROVE_FOR_READY`（限定范围，PR #92 `90533cf` / #187 `93086c1`）；契约仍未 FROZEN，闭环未完成，详见 `api2-authorization-decision-dossier-20261201.zh-CN.md` §1。

## 1. 闭环边（谁 → 谁）状态

| # | 闭环边 | 状态 | 真实证据 | 未完成 |
|---|---|---|---|---|
| 1 | Compiler 生成 `/2` Artifact | **已实现并合并** | `contracts/2` 五份 Schema；`internal/sl16` Build/Verify；真实资产全量测试 PASS（Issue #62 第十九轮）；#63/#65/#66/#67/#68/#69/#72/#74/#75/#76/#78/#79/#80/#81 均已合并，独立复评 0 P1 | 未发布 |
| 2 | Publisher → Compiler（原生 `/2` 包消费） | **双向真实 CI PASS + 发布流水线 dry-run 成功** | Publisher CI 检出 pinned Compiler 源码构建 `skillc2` 执行 `/2` 链接门禁（linux+windows）；Compiler CI 检出 pinned Publisher 生成原生 `/2` 包后 `TestRealPublisherInterfacePackage` PASS；Publisher release dry-run（`dry_run_ref=main`）真实 success（run 46648768409；artifact 12,066,679 B；`TestCompiler2CheckAcceptsGeneratedInterfacePackage`/`RejectsLegacyV1Alpha1Manifest` PASS；未发布） | Publisher 未发布；G0-06 未满足 |
| 3 | Source Bundle → Compiler（interim bridge） | **真实数据 E2E + CI PASS** | ca-skills bridge（真实 3GPP bundle 本机）+ Compiler `TestRealSR031SchemaOnlyPackage`；CI 用 pinned synthetic 包真实执行 | 正式 SR-031 Bundle 未发布；interim 非冻结 wire |
| 4 | Publisher + Source Bundle 同一 Skill | **CI/本机真实 PASS** | `TestCrossProducerAPIConsumptionLoop`（2 依赖、3 contexts、external OAS3 root；CI run 已记录） | 同上 |
| 5 | Compiler → Runtime（Artifact handoff） | **真实 artifact + Runtime 消费 + 确定性 drift** | Compiler CI 上传 `compiler-api2-artifact-handoff`（provenance 固定 `COMPILER_COMMIT`）；Runtime `TestConsumeCompilerProducedArtifactHandoff`（linux+windows）；Runtime `handoff-drift` job `RUNTIME_HANDOFF_FIXTURE_MATCHES_COMPILER_OUTPUT` | Runtime 未接线执行 |
| 6 | Runtime 消费 `/2`（产品接线） | **未实施（Gate A 已 `APPROVE_FOR_READY`；Gate B / 冻结未启动）** | consumer 包（decode/validate/Context/requestSchema 恢复）+ wiring 方案（ca-runtime PR #184，merged `ce919a4`）；Gate A 第四轮独立复核 `APPROVE_FOR_READY`（限 A 组语义，PR #92 `90533cf` / #187 `93086c1`，见决策卷宗 §1） | `contracts/2` 正式 FROZEN（Gate B）与接线启动授权；RuntimeHost/ArtifactResolver 接入；执行语义（when/scripts/evidence）未冻结 |
| 7 | Skill Studio 消费 `/2` | **未实施（BLOCKED_EXTERNAL_INPUT）** | 只读迁移清单（Studio PR #310，M1–M13/S1–S6）；Issue #308 wait 条件 | `/2` 契约正式冻结/发布；迁移未授权 |
| 8 | 发布/冻结闭环 | **材料齐备、未授权** | Compiler/Publisher/SR-031 readiness 文档；三条受保护发布流水线（Compiler guarded workflow、Publisher 授权门禁、SR-031 guarded workflow）；未授权发布尝试均被真实 CI 拒绝（见 §2）；Publisher 发布布局缺陷（旧 v1.1.0 `runtime/` 树假设）已由 dry-run 发现并修复（ca-client-tools PR #54，merged `99541d9`），新增 fail-closed layout 断言 | Gate B 冻结授权（Gate A 已 `APPROVE_FOR_READY`）；三处发布授权；SR-031 签认 |

## 2. 受保护发布/冻结路径的真实验证

| 生产者 | dry-run / 资产构建 | 未授权发布尝试（应按设计拒绝） |
|---|---|---|
| Compiler 3.0.0 | success（run 46641006536；artifact 41,359,927 B；四平台确定性） | failure（run 46641062434）：`contract status is FREEZE_CANDIDATE, not FROZEN` |
| SR-031 | success（run 46641804812；结构 gate） | failure（run 46641870878）：`CA_OPENAMSM_READ_TOKEN missing` |
| Provider 2.0.0 | dry-run **success**（run 46648768409；`dry_run_ref=main`；artifact 12,066,679 B；真实 Compiler `/2` 门禁 PASS；未发布）。注：首次 dry-run 46645589317 失败暴露旧 `runtime/` 布局缺陷，已修复（PR #54） | failure（run 46644210255）：`PROVIDER_RELEASE_APPROVED not 'true'` |

## 2.1 dry-run 发布资产的独立复核（不信任 workflow 输出）

对两条 dry-run 的 workflow artifact 做**独立脚本复核**（Python stdlib；下载后重新计算/解析）：

| 检查 | Compiler（run 46641006536） | Provider（run 46648768409） |
|---|---|---|
| `SHA256SUMS` 覆盖范围 | 恰为 7 个资产，逐项哈希匹配 | 恰为 4 个资产，逐项哈希匹配 |
| 资产布局 | 四平台 `skillc2` + WASM + `wasm_exec` + contracts zip | 三平台归档 + OS-neutral interface zip |
| 内容载体 digest/trust 字段 | contracts zip 内 JSON **0 命中**；5 份 schema + contract-package + README + PROVIDER-HANDOFF | `package.json`/schemas **0 命中**；`files[]` 仅含 `path` |
| `/2` 身份 | contracts zip 条目全部位于 `contracts/2/` | `apiVersion=interface-package/2`、`languageTarget=v1.6.0`、`publisher.kind=provider` |
| 归档内容 | — | 无历史 `runtime/` 树、无 `tool-catalog.yaml`/`capabilities.json`；三个平台归档与 standalone zip 的 `interface/` 树**逐字节一致** |
| runtime bindings | — | `ca.tool-provider-runtime-bindings/v2`，全部 `$ref` 指向 archive 内 `interface/schemas/*` 且可解析 |

结论：dry-run 资产在独立复核下满足发布就绪资料中的全部不变量；**仍是 dry-run（未发布）**。

## 2.2 发布资产跨资产 E2E（本机 WSL，非 CI）

用**两条 dry-run 的真实发布资产**做一次 CI 之外的端到端验证：

- 输入：Compiler dry-run 的 `skillc2_v3.0.0-dry-run_linux_amd64`（artifact 46641006536）+ Provider dry-run 的 `ca-client-tools_interface_0.0.0.zip`（artifact 46648768409）+ SR-031 synthetic bridge package（interim，非发布物）；
- 构造真实 `/2` BuildRequest（`apiVersion=connectionagent.io/compiler-build-request/2`，skill 声明 provider capability + `tgpp-common` external requestSchema root）；
- 用 dry-run 发布的 `skillc2` 依次执行 `check`/`inspect`/`build`/`verify`：

| 命令 | 结果 |
|---|---|
| `skillc2 check` | `success=true`、`diagnostics=[]`（BuildResult `/2`） |
| `skillc2 inspect` | DependencyInspection `/2`：provider（3 capability / 3 callable / schema exports）与 tgpp-common 均被识别 |
| `skillc2 build` | `success=true`；dependencyClosure 含 provider（observation callable + g4 schemas）与 tgpp-common（openapi-3.0 root export） |
| `skillc2 verify` | `success=true` |
| 产物 | `manifest.json`（`compiler-artifact/2`、`generator=ca-skill-compiler 3.0.0`、`languageTarget=v1.6.0`）+ compiled procedure/ingress-links/request-schema descriptor |
| requestSchema descriptor | `rootDialect=openapi-3.0`，`rootLocation={dependencyId: tgpp-common, sourceFile: openapi-source/standard/root.yaml, pointer: #/components/schemas/Top}` |
| digest/trust 扫描 | artifact 全树 `NO_DIGEST_KEYS` |
| artifact SHA-256 | manifest `a7e0e230…`、ingress-links `ba008b3f…`、procedure `c5bd0216…`、descriptor `c29f15f7…` |

结论：**发布形态的 Compiler 二进制确实能消费发布形态的 Provider `/2` 包**并生成真实 `/2` Artifact（含外部 OAS3 requestSchema 根）；这独立于 CI 的 `go test` 门禁，但仍不是 Runtime 执行验收，也不改变 AC 状态。

## 2.3 发布形态二进制复现 Runtime 所消费的 handoff artifact（逐字节）

在 §2.2 的基础上，用 **dry-run 发布的 `skillc2` 二进制** + **Runtime fixture 中已提交的 pinned 快照字节**（provider `2.0.0-rc.1`、tgpp-common）构造完整的 3-Capability BuildRequest，重新构建 handoff artifact：

| 产物文件 | Runtime fixture 已提交 blob | released-binary 重建 | 结果 |
|---|---|---|---|
| `artifact/manifest.json` | `4910c634…` | `4910c634…` | **MATCH** |
| `artifact/skills/demo/compiled/ingress-links.json` | `ba008b3f…` | `ba008b3f…` | **MATCH** |
| `artifact/skills/demo/compiled/procedure.json` | `05f72931…` | `05f72931…` | **MATCH** |
| `artifact/skills/demo/compiled/request-schema/descriptor.json` | `c29f15f7…` | `c29f15f7…` | **MATCH** |

同时 `skillc2 build`/`verify` 均 `success=true`，dependencyClosure 解析到 provider `2.0.0-rc.1` 与 tgpp-common。

结论：**发布形态 Compiler 二进制的输出与 Runtime CI 所消费/漂移守卫的 fixture 逐字节一致**——Compiler→Runtime 的 `/2` handoff 在"发布二进制"层面可复现，而不只是在源码测试层面。仍不构成 Runtime 产品验收，也不改变 AC-013-03 状态。

## 2.4 发布形态 WASM 资产功能验证（Node，CI 之外）

Compiler dry-run 同时产出 `skillc2-v3.0.0-dry-run.wasm` + `wasm_exec-v3.0.0-dry-run.js`（artifact 46641006536）。在 Node（wasm_exec Go runtime）中加载发布 WASM，并用 §2.3 的同一份 3-Capability BuildRequest 调用其导出函数：

| 调用 | 结果 |
|---|---|
| `skillc2Check(request)` | `connectionagent.io/compiler-build-result/2`、`success=true`、0 diagnostics |
| `skillc2Build(request)` | `result.success=true`、4 个 artifact 文件 |
| wasm 产物 `manifest.json` | SHA-256 `4910c634…` —— **与 Runtime fixture Git blob 完全一致**（与原生 CLI 输出相同） |
| `skillc2Verify(request, files)` | 0 diagnostics |
| `skillc2Inspect(request)` | `connectionagent.io/compiler-dependency-inspection/2`、0 diagnostics |

结论：发布形态 WASM 资产可被 JS 宿主实际调用，且其 Build 输出与原生二进制/Runtime fixture 逐字节一致——为 Studio 未来以 WASM 方式消费 `/2` 提供可执行证据。仍不是 Runtime/Studio 产品验收，不改变 AC。

## 3. AC 真实状态（不得升级）

| AC | 状态 | 说明 |
|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性） | 不重跑 |
| AC-013-02 | 实现完成并合并 + 独立复评已记录；**非 PASS** | 剩余为正式发布证据 |
| AC-013-03 | **A 组语义 `APPROVE_FOR_READY`（限定）；契约仍冻结候选** | 未 FROZEN（Gate B 未启动）；真实 Runtime 接线未执行；B 组 additive |
| AC-013-04 | PARTIAL | 正式 SR-031 Golden 仍 BLOCKED |
| AC-013-05 | BLOCKED | 发布授权 |
| AC-013-06 | PARTIAL | 正式 3GPP Common Package 未发布 |
| AC-013-07 | BLOCKED | 07a/07b/07g 待正式 Source Bundle |
| AC-029-05 | BLOCKED | Provider 2.0.0 / G0-06 |
| AC-029-10 | 本机真实资产 PASS；CI Owner step NOT_RUN | 不得写成 CI PASS |

## 4. "完整闭环"还差什么（按依赖顺序）

1. **AC-013-03 A 组字段冻结决议 — 已完成**（2026-12-02 第四轮独立复核 `APPROVE_FOR_READY`，限定范围；输入包：`docs/design/ac-013-03-field-freeze-input-20261201.zh-CN.md`）；剩余为 Gate B 落地；
2. `contracts/2` 状态 `FREEZE_CANDIDATE → FROZEN`（独立复评 + PR）；
3. 三处发布授权（任一顺序，均独立）：
   - Compiler 3.0.0 Tag/Release（执行已验证的 guarded pipeline）；
   - Provider 2.0.0 Release（设置 `PROVIDER_RELEASE_APPROVED`）；
   - SR-031 Owner 签认 + `CA_OPENAMSM_READ_TOKEN` + `SR031_RELEASE_APPROVED`；
4. Runtime `/2` 接线实施（wiring 方案已入仓），先只读接入再逐步放开执行语义；
5. Studio 迁移启动（清单已入仓）；
6. 每项完成后按"AC 真实状态"规则补证据，不因合并/CI PASS 升级 PASS。

## 5. 明确不声称

- 本文件不声称 `/2` 消费闭环已完成；
- 不声称任何 Release/Tag 已创建；
- 不声称任何 AC 已升级；
- 不把 dry-run/CI PASS 当作产品验收。
