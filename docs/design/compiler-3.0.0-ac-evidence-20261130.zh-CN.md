# Compiler 3.0.0 / API `/2` — AC 证据矩阵与移交快照

> 文档类型：实施证据矩阵（非设计权威、非发布声明）
> 状态：**PENDING_INDEPENDENT_REVIEW**；不改变 SR-013 / SR-029 状态，不构成 APPROVE。
> 创建日期：2026-11-30
> 全局评审范围：继承根目录 Agent.md 的 review_scope
> 本文局部非目标：发布 Compiler 3.0.0、修改 SR 状态、把 NOT_RUN / BLOCKED 写成 PASS。

## 1. 固定快照

| 项目 | 固定值 |
|---|---|
| 设计基线 | `ca-agent-next@a309537630c7c481208771147c3ea2a318144592` |
| Compiler Base | `255ab85fa5abb4b0bf36656bf64250cafebf45cb` |
| 移交 Head | `e52f60f2745b721b60da33c501ed2ee9d27b6b11` |
| 官方输入门禁 Head（CI 已执行） | `c331a0288bdd05bedc2bac5421a283fee1ebb7d5` |
| 实施分支 | `feat/compiler-api2-contracts-20261130` |
| 实施 PR | [Compiler #63](https://github.com/odango-chan/ca-skill-compiler/pull/63)（Draft） |
| 门禁分析 PR | [Next #169](https://github.com/odango-chan/ca-agent-next/pull/169)（Draft） |
| 追踪 Issue | #62（OPEN；未创建重复主追踪 Issue） |
| CA-SL 正式输入 | `ca-sl-1.6.0` → `ce6301fd83f7e214044c7c13c3dcc400a6ec0b95` |
| Owner 正式输入 | `owner-mas-1.6.0` → `989e064cc02d4851d1e334a226bbcfd37524d5a3` |
| Provider | 最新仍 `v1.2.0`；G0-06 MISSING |
| SR-031 Source Bundle | DRAFT，未发布；AC-013-07 BLOCKED |

### 1.1 CI 运行记录（本轮实测，非推断）

| 工作流 | Run | Head | 结论 | 实际执行的步骤 |
|---|---|---|---|---|
| Compiler 3.0.0 official input gates | [46370648746](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46370648746) | `c331a02` | success | 官方 CA-SL 资产下载 + 摘要校验 + 24 项 Golden 实际执行 + 提交报告逐字节比对 + 固定 Python 互操作 |
| CA Skill Compiler integration acceptance | [46370648749](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46370648749) | `c331a02` | success | 全量 Go 测试、vet、Native/WASM 构建、CLI E2E、v1alpha5 + API2 真实 Chromium Worker parity |
| Compiler 3.0.0 official input gates（修复前） | [46370390216](https://github.com/odango-chan/ca-skill-compiler/actions/runs/46370390216) | `5f03b86` | failure | 前 5 步通过（官方资产 + 24 Golden + 报告比对）；Owner 资产返回 404（仓库私有） |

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

**状态：冻结候选（freeze candidate）**。正式冻结仍待独立复评。

## 3. 逐 AC 状态

| AC | 状态 | 证据 | 未满足项 |
|---|---|---|---|
| AC-013-01 | PASS（历史隔离 PoC/归档完整性，不重跑） | Next 固定归档 `39ccb00…`；Issue #102 | — |
| AC-013-02 | **PARTIAL / PASS（语言本地）** | `internal/sl16`：Contract/Procedure/Predicates 解析；event-only 与 input-typed `when`；标准 CheckedExpr/DescriptorSet；G.4 校验与闭包；SourcePath；测试全部通过；24 项 Golden 已在 CI 从官方资产实际执行 | nullable `[T,"null"]` 双态 lowering 未实现（G0-013 仅结果层面符合）；外部 OAS3 转 AC-013-07 |
| AC-013-03 | **冻结候选** | `contracts/2` 五份 Schema；`internal/api2` DTO/解码/校验；14/14 形状用例 | 正式冻结需独立复评；下游 Provider 不得当作正式消费契约 |
| AC-013-04 | **PARTIAL** | `internal/sl16/build.go` Build/Verify；两次构建字节一致；篡改/缺文件/旧版本拒绝；`cmd/skillc2` CLI E2E；WASM 构建；API2 真实 Chromium Worker parity 已在 **CI** 执行（run 46370648749 步骤 13） | OAS3 用例 BLOCKED；真实 Provider Package BLOCKED |
| AC-013-05 | BLOCKED | — | 前置未全 + 无发布授权 |
| AC-013-06 | **PARTIAL / BLOCKED** | Schema-only 依赖不生成 binding；零 Capability roots 合法（binding 为空） | SR-030 正式 Host Context Package 未发布，正式正例未取证 |
| AC-013-07 | BLOCKED / NOT_RUN | 外部 OAS3 在本地 G.4 路径显式 fail-closed | SR-031 Source Bundle 未发布 |
| AC-029-03/06/07 | PASS（实施范围） | to-one binding + 负例；1.6.0-only 拒绝 | — |
| AC-029-05 | BLOCKED | 仅 TEST_FIXTURE_ONLY 算法验证 | Provider 2.0.0 / Codec READ |
| AC-029-10 | PASS（真实 Owner，TEST_FIXTURE_ONLY 派生） | `tests/owner`：22/22 binding、44 Schema exports、Verify 通过 | 正式 Publisher Interface Package 未发布 |

## 4. Golden 与互操作证据

- 24 项正式 Golden：[`tests/golden/report-20261130.json`](../../tests/golden/report-20261130.json)。CI 从官方 `ca-sl-1.6.0-language.zip` 解包执行，资产摘要 `282c088…` 校验通过，`release_provenance_test.go` 证明 vendored 文件与官方资产逐字节相同，且提交报告与新一次执行 `cmp` 逐字节一致（run 46370648746）。结果：11 PASS + 1 PASS_WITH_LIMITATION（G0-013）+ 5 NOT_APPLICABLE_HOST + 7 BLOCKED_SR031。
- Go→Python：`tests/interop`。CI 使用 setup-python 3.14.6 + protobuf 7.36.2 + cel-expr-python 0.1.4，`Env.deserialize(Any)` 真实求值 3/3 一致（run 46370648746 步骤 10 **success**）。日志：`python interop: {"status": "PASS", "python": "3.14.6", "protobuf": "7.36.2", "typeUrl": "type.googleapis.com/cel.expr.CheckedExpr", ...}`。
- Chromium Worker parity：`scripts/chromium-api2.mjs` 在真实 headless Chromium + WASM 下运行，5 个 artifact 与 Native 逐字节一致（run 46370648749 步骤 13 **success**；日志 `{"status":"PASS","typeUrl":"connectionagent.io/compiler-build-result/2","files":[...],"outputFiles":4,"transportBytes":4087}`）。此前"PR 使用 base 工作流定义因此未执行"的判断**不成立**，已更正。
- 真实 Owner：`tests/owner` 本地 PASS（真实解包目录）；CI 未配置 `OWNER_RELEASE_TOKEN`，官方 Owner 私有资产不可匿名获取 → CI 记为 **NOT_RUN**（不可写成 PASS）。

## 5. 发布门槛清单（当前）

| 门槛 | 状态 |
|---|---|
| `/2` DTO/Manifest 正式冻结 | 候选；待独立复评 |
| CA-SL 1.6.0 正式语义消费 | PARTIAL（nullable 未完成；语言其余门禁 CI 已执行） |
| Owner 1.6.0 真实 Package 消费 | 本地 PASS（TEST_FIXTURE_ONLY 派生 Interface Package）；CI NOT_RUN（私有仓库无凭据） |
| Provider 2.0.0 真实 Package 消费 | BLOCKED |
| 24 项 Golden 实际执行 | CI PASS：官方资产 + 摘要校验 + 逐字节溯源 + 12 项 Compiler 执行，其余 12 项 Host/Blocked 如实标注 |
| Go/Python 互操作 | CI PASS（run 46370648746，CPython 3.14.6 / protobuf 7.36.2） |
| Build/Verify 正反向 | PASS（非 OAS3 / 非 Provider） |
| Native/WASM/Chromium CI | CI PASS：Native/WASM 构建 + v1alpha5 Chromium parity + API2 Chromium Worker parity（run 46370648749） |
| 重复构建确定性 | PASS（逐文件字节比较） |
| 全部必需 AC 真实证据 | 未满足（AC-013-05/07、AC-029-05 BLOCKED） |

## 5.1 nullable lowering 的设计阻塞（需 Next 裁决）

EC02 §3.5 要求 `[T, "null"]` 用 wrapper message 的 oneof 区分 Value 与 Explicit Null，但没有冻结 `is_null` 分支的 wire 类型（布尔标记、`google.protobuf.NullValue` 枚举、还是空消息），也没有冻结 `input.x == null` / `!= null` 的 lowering 规则与 DescriptorSet 形状。Compiler 不得自行发明该 wire 契约（否则会与 Python Runtime / Host 不兼容），因此在 Next 冻结前：

- nullable 字段的任何非 `has()` 读取按 `CEL_INVALID` fail-closed；
- AC-013-02 保持 **PARTIAL**，G0-013 只记结果层面符合，不记 PASS。

建议 Next 在 SR-013 / EC02 中冻结：`is_null` 的分支类型、`== null`/`!= null` 的规范 lowering、以及 DescriptorSet 是否包含 wrapper message。此问题需 ChatGPT/GPT-6 复评。

## 6. 明确不声称

- 不声称 SR-013 / SR-029 READY 或 APPROVE。
- 不声称 Compiler 3.0.0 已发布、G0 PASS 或产品合格。
- 不声称 G0-06 / G0-07 有任何进展。
- 不把 TEST_FIXTURE_ONLY 派生 manifest、本地 Owner 测试或本地 Python 互操作写成 CI 通过；CI 已实际执行的部分只按运行记录引用。
- 不声称 Provider 私有/未发布资产已消费。

## 7. 复评请求（ChatGPT / GPT-6）

1. `contracts/2` 五份 Schema 是否可作为正式冻结基线（含 `validationScope.status=STATIC_LANGUAGE_VALIDATION`、无摘要字段、Source Bundle 暂缺）。
2. AC-013-02 的 nullable 未实现是否必须以 BLOCKED 计，还是可保留 PARTIAL 直至补齐；§5.1 的 wire lowering 是否应按建议在 Next 冻结。
3. 24 项 Golden 的 12/5/7 归属分类是否可接受为当前固定结论。
4. `OWNER_MAS_PACKAGE` 型证据因 Owner 仓库私有而无法匿名取证时，是否只能记 NOT_RUN；以及是否授权以固定摘要的发布物副本作为 vendored 输入。