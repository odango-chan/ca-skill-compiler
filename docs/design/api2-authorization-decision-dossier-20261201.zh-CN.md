# Compiler 3.0.0 / API `/2` 授权决策卷宗（2026-12-01）

> 文档类型：**决策卷宗 / 输入材料**。不是发布声明、不是冻结决定、不是 AC 批准。
> 用途：把当前阻塞收尾的每一项外部决策，收敛为"决策内容 + 现有证据 + 需要执行的动作 + 决策后可验证结果"，便于总控/独立复评逐项裁决。
> 当前基线：Compiler main `a31f3718a4db44dfde75e22b821acd3afe3b267b`（Gate A PR #92 merge）；Runtime main `f193039e666772b98f3aae2232ee9894a3ea5ee3`（Gate A PR #187 merge）；Publisher `99541d9`、SR-031 `e9a5bf9`、Studio `9505e9f`（其余基线沿用原盘点）。
> 相关：`docs/design/api2-closure-status-20261201.zh-CN.md`（闭环矩阵）、`docs/design/ac-013-03-field-freeze-input-20261201.zh-CN.md`（冻结输入包）、`docs/design/compiler-3.0.0-ac-evidence-20261130.zh-CN.md`（AC 证据）。

## 0. 当前状态一句话

Compiler #92 与 Runtime #187 已按单维护者例外串行合并；Gate A `APPROVE_FOR_READY`、Gate B `READY_FOR_FREEZE` 均已留痕。Gate B Freeze PR #94 已于 2026-12-02 合并（merge `deb3f31d4e5ccf3bb1568f4997371df40594a50a`），main 的 `contracts/2.status` 已核实为 `FROZEN`。剩余事项为 Gate C/D/E 的独立发布授权，以及 Gate F/G 的启动授权；契约冻结不代表 Compiler/Provider/SR-031 发布或 Runtime/Studio 产品验收。

## 1. Gate A — AC-013-03 A 组字段冻结

| 项 | 内容 |
|---|---|
| 决策 | 已按 Gate A `APPROVE_FOR_READY` 采纳 A 组 `contextBindings[]` 与 `requestSchema`/`when.resolvedRequestSchemaLocation` 语义；B 组（`scripts[]`、`evidenceGuarantees[]`）继续保持 additive，不纳入本次冻结 |
| 输入 | `ac-013-03-field-freeze-input-20261201.zh-CN.md`：字段形状、双侧实现、8 个待裁决问题、冻结完成判定 |
| 现有证据 | Gate A final review `APPROVE_FOR_READY`；Compiler #92 merged `a31f3718`；Runtime #187 merged `f193039e`；Gate B Compiler/Runtime exact-head review comments 均为 `READY_FOR_FREEZE`（非 GitHub 原生 APPROVED）；handoff fixture 4/4 字节一致 |
| 决策后动作 | 更新 `contracts/2` 状态与版本/$id 策略 → 独立复评 PR → 同步 Next SR-013 |
| 可验证结果 | `contract-package.json` 非 FREEZE_CANDIDATE；发布流水线 frozen gate 放行 |
| 风险/注意 | 不得由实施者自批；`scripts[]`/`evidenceGuarantees[]` 的 Host/Owner 运行时语义未定义，提前冻结会把未定义语义写入正式契约 |

## 2. Gate B — `contracts/2` 状态 FROZEN

| 项 | 内容 |
|---|---|
| 决策 | Gate B 已通过 PR #94 将 `contract-package.json.status` 从 `FREEZE_CANDIDATE` 改为 `FROZEN` 并合入 main（merge `deb3f31d`）；版本保持 `3.0.0`、`apiFamily=2`，五份 Schema 的 `$id`/`apiVersion` 与字节均未改变。 |
| 输入 | 冻结输入包 §5 "冻结完成判定"；Compiler release readiness §3.1 |
| 现有证据 | Gate B 最终定向复核 `READY_FOR_FREEZE`（Issue #62 comment `7337595407`）；Compiler #92 / Runtime #187 已合并；Freeze PR #94 最终 Head `907b9eb6` 的 exact-head CI 3/3 success（runs `46828246828` / `46828246849` / `46828246843`）；八个冻结输入文件 SHA-256 固定记录见 `api2-contract-freeze-record-20261202.zh-CN.md`；合并后 main 状态 `FROZEN`。 |
| 决策后动作 | Freeze PR #94 已完成最终定向复核并合并；Next SR-013 §2/§5.5 同步 PR #190 已建立（待其自身门禁/合并）。Gate C/D/E 的 Tag/Release 仍需各自单独授权。 |
| 风险/注意 | FROZEN 后任何字段改动都需要新契约版本；不能在 FROZEN 前用候选字段做生产契约 |

## 3. Gate C — Compiler 3.0.0 Tag/Release

| 项 | 内容 |
|---|---|
| 决策 | 授权创建 `v3.0.0` tag 并发布 GitHub Release |
| 输入 | `docs/releases/ca-skill-compiler-v3.0.0-readiness.zh-CN.md`；`.github/workflows/compiler-3.0.0-release.yml` |
| 现有证据 | dry-run 真实 success（run 46641006536；四平台确定性构建/WASM/contracts/资产级 SHA256SUMS）；发布尝试 fail-closed（46641062434）；dry-run 资产独立复核 PASS；发布二进制跨资产 E2E + 逐字节复现 Runtime fixture + WASM 功能验证 |
| 决策后动作 | Gate B 合入后推送 annotated `v3.0.0` tag，或在 `v3.0.0` tag ref 上 dispatch `dry_run=false, confirm_release=true`（分支/main dispatch 永不发布）；照 release notes 引用验证矩阵 |
| 可验证结果 | Release 资产与 dry-run 同构；tag 重建重跑全量测试 run 记录 |
| 风险/注意 | 未授权前不得创建 tag；release notes 不得把 PARTIAL/BLOCKED 写成 PASS；下游 Owner 门禁 token 仍 NOT_RUN |

## 4. Gate D — Provider 2.0.0 Release

| 项 | 内容 |
|---|---|
| 决策 | 授权 Provider 2.0.0 发布（设置仓库变量 `PROVIDER_RELEASE_APPROVED=true` 后推送 `v2.0.0` tag） |
| 输入 | `ca-client-tools:docs/provider-2.0.0-release-readiness.md`；`release.yml`（授权门禁 + dry-run_ref） |
| 现有证据 | 真实 Compiler `/2` 链接门禁（CI linux+windows）；release dry-run success（run 46648768409，artifact 12,066,679 B，布局断言修复后）；未授权尝试被拒（46644210255）；发布资产独立复核 |
| 决策后动作 | 设置变量 → tag `v2.0.0` → workflow 执行 → 核对 SHA256SUMS/interface 包布局与 dry-run 一致 |
| 风险/注意 | BREAKING：移除 v1alpha1/`tool-catalog`；G0-06 需发布包被真实消费+验收后才可能 PRESENT，发布本身不等于 G0-06 |

## 5. Gate E — SR-031 Source Bundle Owner 签认与发布

| 项 | 内容 |
|---|---|
| 决策 | ① OpenAMSM Owner 签认源快照（commit + 四文件 blob/字节数）；② 授权 Bundle 发布与 3GPP YAML 再分发 |
| 输入 | `ca-skills:docs/releases/sr-031-source-bundle-release-readiness.md`（§2.1 运营配置项；§4 签认模板）；guarded release workflow |
| 现有证据 | 源锁候选（`PROPOSED_PENDING_SOURCE_SIGN_OFF`）；`--release` fail-closed 三重阻塞；真实 dispatch：dry-run success（46641804812）/授权尝试拒绝（46641870878）；本机真实 3GPP bundle → bridge → Compiler build/verify PASS |
| 决策后动作 | Owner 签认 → 设置 `CA_OPENAMSM_READ_TOKEN` + `SR031_RELEASE_APPROVED=true` → 执行 guarded release → 07a/07b/07g 可启动 |
| 风险/注意 | 不得把原始 3GPP YAML 提交进仓；不得引入 per-file digest；bridge 是 interim wire，不等于正式 Bundle 契约 |

## 6. Gate F — Runtime `/2` 接线启动

| 项 | 内容 |
|---|---|
| 决策 | Gate A/B 后授权启动 Runtime `ArtifactResolver`/RuntimeHost 的 `/2` 接线实施 |
| 输入 | `ca-runtime:docs/design/runtime-api2-wiring-plan-20261201.zh-CN.md`（PLAN_ONLY） |
| 现有证据 | consumer 包 decode/validate/recover + handoff fixture + drift guard；发布二进制逐字节复现 fixture（闭环矩阵 §2.3） |
| 决策后动作 | 按方案实现只读接入 → flag/fail-closed → 测试矩阵 → 独立复评；执行语义（when/scripts/evidence）仍 NOT_RUN 直到 B 组语义冻结 |
| 风险/注意 | AC-013-03 不是"实现接线"即 PASS；需真实 release artifact + live 证据 + 独立复评 |

## 7. Gate G — Studio 迁移启动

| 项 | 内容 |
|---|---|
| 决策 | Gate B/C/D/E 后授权 Studio 启动 1.6.0/`/2` 迁移 |
| 输入 | `ca-skill-studio-demo:docs/design/ca-sl-1.6.0-api2-migration-checklist.md`（只读清单 M1–M13/S1–S6）；Issue #308 治理前提 |
| 现有证据 | 清单与 `docs-governance` 14/14；发布 WASM 已可被 JS 宿主调用并产出与原生一致的 artifact（闭环矩阵 §2.4） |
| 风险/注意 | Studio 迁移不等于产品验收；需 Studio 自身真实验收与独立复评 |

## 8. 当前"已证明 / 未证明"清单

| 已证明（真实证据） | 未证明（不得声称） |
|---|---|
| Compiler `/2` 生成、跨生产者联合消费、handoff 一致性 | Compiler 3.0.0 已发布 / API `/2` 已冻结 |
| 三条发布路径 fail-closed + dry-run 可执行 + 资产独立复核 | Provider 2.0.0 已发布 / G0-06 满足 |
| 发布二进制（原生+WASM）输出与 Runtime fixture 逐字节一致 | Runtime `/2` 已接线 / AC-013-03 PASS |
| 五仓当前 main 全量验证（§5.13） | Studio 已迁移 / 产品验收 |

## 9. 边界

- 本卷宗不执行任何 Gate 动作；不创建 Tag/Release；不设置 secret/variable；不改变 AC 或 SR 状态。
- 每项 Gate 的最终结论需总控/独立复评给出，实施者不得自批。
