# Compiler 3.0.0 / API `/2` 消费闭环状态矩阵（2026-12-01）

> 文档类型：**闭环状态盘点**，不是发布声明、不是 AC 批准、不是完成宣告。
> 用途：把"完成标准（Compiler、Publisher、Source Bundle、Runtime、Skill Studio 形成完整 `/2` 消费闭环）"逐条映射到**当前真实证据**与**未完成项**，供总控判断还差什么。
> 基线：Compiler main `732c1bd`、Publisher main `99541d9`、SR-031 main `e9a5bf9`、Runtime main `ce919a4`、Studio main `9505e9f`（2026-12-01 盘点）。

## 1. 闭环边（谁 → 谁）状态

| # | 闭环边 | 状态 | 真实证据 | 未完成 |
|---|---|---|---|---|
| 1 | Compiler 生成 `/2` Artifact | **已实现并合并** | `contracts/2` 五份 Schema；`internal/sl16` Build/Verify；真实资产全量测试 PASS（Issue #62 第十九轮）；#63/#65/#66/#67/#68/#69/#72/#74/#75/#76/#78/#79/#80/#81 均已合并，独立复评 0 P1 | 未发布 |
| 2 | Publisher → Compiler（原生 `/2` 包消费） | **双向真实 CI PASS + 发布流水线 dry-run 成功** | Publisher CI 检出 pinned Compiler 源码构建 `skillc2` 执行 `/2` 链接门禁（linux+windows）；Compiler CI 检出 pinned Publisher 生成原生 `/2` 包后 `TestRealPublisherInterfacePackage` PASS；Publisher release dry-run（`dry_run_ref=main`）真实 success（run 46648768409；artifact 12,066,679 B；`TestCompiler2CheckAcceptsGeneratedInterfacePackage`/`RejectsLegacyV1Alpha1Manifest` PASS；未发布） | Publisher 未发布；G0-06 未满足 |
| 3 | Source Bundle → Compiler（interim bridge） | **真实数据 E2E + CI PASS** | ca-skills bridge（真实 3GPP bundle 本机）+ Compiler `TestRealSR031SchemaOnlyPackage`；CI 用 pinned synthetic 包真实执行 | 正式 SR-031 Bundle 未发布；interim 非冻结 wire |
| 4 | Publisher + Source Bundle 同一 Skill | **CI/本机真实 PASS** | `TestCrossProducerAPIConsumptionLoop`（2 依赖、3 contexts、external OAS3 root；CI run 已记录） | 同上 |
| 5 | Compiler → Runtime（Artifact handoff） | **真实 artifact + Runtime 消费 + 确定性 drift** | Compiler CI 上传 `compiler-api2-artifact-handoff`（provenance 固定 `COMPILER_COMMIT`）；Runtime `TestConsumeCompilerProducedArtifactHandoff`（linux+windows）；Runtime `handoff-drift` job `RUNTIME_HANDOFF_FIXTURE_MATCHES_COMPILER_OUTPUT` | Runtime 未接线执行 |
| 6 | Runtime 消费 `/2`（产品接线） | **未实施（BLOCKED_ON_AC_013_03_FREEZE）** | consumer 包（decode/validate/Context/requestSchema 恢复）+ wiring 方案（ca-runtime PR #184，merged `ce919a4`） | AC-013-03 A 组冻结；RuntimeHost/ArtifactResolver 接入；执行语义（when/scripts/evidence）未冻结 |
| 7 | Skill Studio 消费 `/2` | **未实施（BLOCKED_EXTERNAL_INPUT）** | 只读迁移清单（Studio PR #310，M1–M13/S1–S6）；Issue #308 wait 条件 | `/2` 契约正式冻结/发布；迁移未授权 |
| 8 | 发布/冻结闭环 | **材料齐备、未授权** | Compiler/Publisher/SR-031 readiness 文档；三条受保护发布流水线（Compiler guarded workflow、Publisher 授权门禁、SR-031 guarded workflow）；未授权发布尝试均被真实 CI 拒绝（见 §2）；Publisher 发布布局缺陷（旧 v1.1.0 `runtime/` 树假设）已由 dry-run 发现并修复（ca-client-tools PR #54，merged `99541d9`），新增 fail-closed layout 断言 | AC-013-03 A 组冻结决议；三处发布授权；SR-031 签认 |

## 2. 受保护发布/冻结路径的真实验证

| 生产者 | dry-run / 资产构建 | 未授权发布尝试（应按设计拒绝） |
|---|---|---|
| Compiler 3.0.0 | success（run 46641006536；artifact 41,359,927 B；四平台确定性） | failure（run 46641062434）：`contract status is FREEZE_CANDIDATE, not FROZEN` |
| SR-031 | success（run 46641804812；结构 gate） | failure（run 46641870878）：`CA_OPENAMSM_READ_TOKEN missing` |
| Provider 2.0.0 | dry-run **success**（run 46648768409；`dry_run_ref=main`；artifact 12,066,679 B；真实 Compiler `/2` 门禁 PASS；未发布）。注：首次 dry-run 46645589317 失败暴露旧 `runtime/` 布局缺陷，已修复（PR #54） | failure（run 46644210255）：`PROVIDER_RELEASE_APPROVED not 'true'` |

## 3. AC 真实状态（不得升级）

| AC | 状态 | 说明 |
|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性） | 不重跑 |
| AC-013-02 | 实现完成并合并 + 独立复评已记录；**非 PASS** | 剩余为正式发布证据 |
| AC-013-03 | **冻结候选**；A/B 组冻结输入包已入仓 | 未冻结；真实 Runtime 集成未执行 |
| AC-013-04 | PARTIAL | 正式 SR-031 Golden 仍 BLOCKED |
| AC-013-05 | BLOCKED | 发布授权 |
| AC-013-06 | PARTIAL | 正式 3GPP Common Package 未发布 |
| AC-013-07 | BLOCKED | 07a/07b/07g 待正式 Source Bundle |
| AC-029-05 | BLOCKED | Provider 2.0.0 / G0-06 |
| AC-029-10 | 本机真实资产 PASS；CI Owner step NOT_RUN | 不得写成 CI PASS |

## 4. "完整闭环"还差什么（按依赖顺序）

1. **AC-013-03 A 组字段冻结决议**（输入包：`docs/design/ac-013-03-field-freeze-input-20261201.zh-CN.md`）；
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
