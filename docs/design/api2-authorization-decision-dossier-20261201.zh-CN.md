# Compiler 3.0.0 / API `/2` 授权决策卷宗（2026-12-01）

> 文档类型：**决策卷宗 / 输入材料**。不是发布声明、不是冻结决定、不是 AC 批准。
> 用途：把当前阻塞收尾的每一项外部决策，收敛为"决策内容 + 现有证据 + 需要执行的动作 + 决策后可验证结果"，便于总控/独立复评逐项裁决。
> 基线：Compiler `3197573`、Publisher `99541d9`、SR-031 `e9a5bf9`、Runtime `ce919a4`、Studio `9505e9f`（2026-12-01）。
> 相关：`docs/design/api2-closure-status-20261201.zh-CN.md`（闭环矩阵）、`docs/design/ac-013-03-field-freeze-input-20261201.zh-CN.md`（冻结输入包）、`docs/design/compiler-3.0.0-ac-evidence-20261130.zh-CN.md`（AC 证据）。
> 2026-12-02 收档：Gate A 第四轮独立复核结论为 `APPROVE_FOR_READY`（限定范围）；本卷宗同步 Gate A 状态，其余 Gate 未执行，冻结/发布授权仍待裁决。

## 0. 当前状态一句话

生产端（Compiler/Publisher）与跨生产者、Compiler→Runtime handoff 的证据已收敛且发布路径全部 fail-closed。**Gate A（AC-013-03 A 组字段冻结）已于 2026-12-02 由第四轮独立复核判定 `APPROVE_FOR_READY`（限定范围）；Gate B–G 仍未执行。** 剩余外部决策为 Gate B（冻结落地）、Gate C/D/E（三项发布授权）与 Gate F/G（两项启动实施），本仓不再有可独立推进的工程项。

## 1. Gate A — AC-013-03 A 组字段冻结

| 项 | 内容 |
|---|---|
| 决策 | 是否按冻结输入包的 A 组结论冻结 `contextBindings[]` 与 `requestSchema`/`when.resolvedRequestSchemaLocation`；B 组（`scripts[]`、`evidenceGuarantees[]`）是否保持 additive |
| 输入 | `ac-013-03-field-freeze-input-20261201.zh-CN.md`：字段形状、双侧实现、8 个待裁决问题、冻结完成判定 |
| 现有证据 | Compiler 生成 + Runtime `RecoverContextBindings`/`RecoverRequestSchemas`；handoff fixture 端到端；**发布二进制逐字节复现 fixture**（闭环矩阵 §2.3）；WASM 同源验证（§2.4） |
| 决策后动作 | 更新 `contracts/2` 状态与版本/$id 策略 → 独立复评 PR → 同步 Next SR-013 |
| 可验证结果 | `contract-package.json` 非 FREEZE_CANDIDATE；发布流水线 frozen gate 放行 |
| 风险/注意 | 不得由实施者自批；`scripts[]`/`evidenceGuarantees[]` 的 Host/Owner 运行时语义未定义，提前冻结会把未定义语义写入正式契约 |
| **当前状态（2026-12-02 收档）** | **`APPROVE_FOR_READY`**（限定 Gate A / API `/2` 冻结候选的静态契约与 Compiler/Runtime 消费语义；独立模型复核结论，非 GitHub 原生 `APPROVED`；PR #92 / #187 仍 OPEN / Draft，`contracts/2` 仍 `FREEZE_CANDIDATE`） |
| 收档固定快照 | Compiler PR [#92](https://github.com/odango-chan/ca-skill-compiler/pull/92) Head `90533cf9e331027581c734045fac382dd259f3f4` / Base `d0d2013d18c6c0554b593916ffcb0f57d889ee06`；Runtime PR [#187](https://github.com/odango-chan/ca-runtime/pull/187) Head `93086c16179c09f478aed902f65306a53159bee9` / Base `980ecb2c593127bfc0b91eb9dd925154e3a82407`；收档复核时两仓 Head/Base 与评审快照一致，未发生后续变化 |
| 独立复核留痕 | Compiler [review 6144396344](https://github.com/odango-chan/ca-skill-compiler/pull/92#pullrequestreview-6144396344)；Runtime [review 6144396639](https://github.com/odango-chan/ca-runtime/pull/187#pullrequestreview-6144396639)；Issue #62 第四轮裁决 [7334169604](https://github.com/odango-chan/ca-skill-compiler/issues/62#issuecomment-7334169604) |
| exact-head CI | Compiler [46803294182](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46803294182) / [46803294141](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46803294141) / [46803294123](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46803294123) 均 success（official-inputs 的真实 MAS Owner 包消费步骤为 skipped，不计为已执行）；Runtime [46803330173](https://github.com/odango-chan/ca-runtime/actions/runs/46803330173) success（`consumer-gate` ubuntu/windows 与 `handoff-drift`） |
| 非阻断后续（不改变结论） | ① `DecodeArtifactManifestJSON` 当前先 typed decode、后 raw-token presence scanner；scanner 仍重新读取原始 bytes 并在返回前拒绝重复 key，但应后续前置到 typed decode 之前，或修正"任意 struct/map 转换前"的文档表述；② OAS3 pointer regex 要求所有深层 token 非空，而 RFC 6901 允许空 token；当前三层一致，后续需明确这是有意子集，或统一放宽并补解析测试 |
| Gate B 启动条件 | Gate A 收档结论经总控确认后，单独授权 `contract-package.json.status = FROZEN` 与版本/`$id` 策略，完成独立复评与发布前全量真实资产测试；未授权前不得冻结 |

## 2. Gate B — `contracts/2` 状态 FROZEN

| 项 | 内容 |
|---|---|
| 决策 | Gate A 结论落地为 `contract-package.json.status = FROZEN` + 版本策略（是否需要新的契约版本号） |
| 输入 | 冻结输入包 §5 "冻结完成判定"；Compiler release readiness §3.1 |
| 现有证据 | 五份 Schema 与 `contract-package.json` 已入仓；发布流水线在 FROZEN 前拒绝发布（真实 CI 验证，run 46641062434） |
| 决策后动作 | 独立复评 PR 合入；Tag/Release 前最后一轮真实资产全量测试 |
| 风险/注意 | FROZEN 后任何字段改动都需要新契约版本；不能在 FROZEN 前用候选字段做生产契约 |

## 3. Gate C — Compiler 3.0.0 Tag/Release

| 项 | 内容 |
|---|---|
| 决策 | 授权创建 `v3.0.0` tag 并发布 GitHub Release |
| 输入 | `docs/releases/ca-skill-compiler-v3.0.0-readiness.zh-CN.md`；`.github/workflows/compiler-3.0.0-release.yml` |
| 现有证据 | dry-run 真实 success（run 46641006536；四平台确定性构建/WASM/contracts/资产级 SHA256SUMS）；发布尝试 fail-closed（46641062434）；dry-run 资产独立复核 PASS；发布二进制跨资产 E2E + 逐字节复现 Runtime fixture + WASM 功能验证 |
| 决策后动作 | Gate B 合入后推送 `v3.0.0` tag（annotated）或 dispatch `dry_run=false, confirm_release=true`；照 release notes 引用验证矩阵 |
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
