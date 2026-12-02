# CA Skill Compiler 3.0.0 / API `/2` 发布就绪资料（供 Tag/Release 授权使用）

> 状态：**CONTRACT_FROZEN / NOT_RELEASED / RELEASE_NOT_AUTHORIZED**。
> 本文是 Tag/Release 授权前的证据与检查清单，不是发布声明；不创建 tag、不发布 Release、不宣称正式发布完成。
> 当前基线：Compiler main 已包含 Gate B Freeze PR #94（merge `deb3f31d4e5ccf3bb1568f4997371df40594a50a`）；Runtime main `f193039e666772b98f3aae2232ee9894a3ea5ee3`；main `contracts/2.status=FROZEN`。该状态仅表示契约冻结，不表示 Compiler 3.0.0 已发布。

## 1. 发布范围（3.0.0 / API `/2`）

| 项 | 内容 |
|---|---|
| 语言目标 | `connectionagent.io/v1.6.0`（仅此一项；无 v1alpha5/Development 兼容路径） |
| Compiler version | `3.0.0`（`internal/api2` 常量） |
| 契约族 | `contracts/2/` 五份 Schema + `contract-package.json` + `README.md` + `PROVIDER-HANDOFF.md`：`compiler-build-request/2`、`compiler-build-result/2`、`compiler-dependency-inspection/2`、`compiler-artifact/2`、`interface-package/2` |
| CLI | `skillc2`（`check/build/verify/inspect`）+ Native/WASM 构建 |
| 文档 | `docs/design/compiler-3.0.0-ac-evidence-*.zh-CN.md`、AC-013-03 冻结输入包、本资料 |
| 不包含 | Provider 2.0.0 / Owner / SR-031 / Runtime 的发布；任何 downstream 产品验收声明 |

## 2. 验证矩阵（历史全量验证基线 main `bcd219c` / 上一验证点 `38b9fae`；Gate A/B 最新集成与复核快照见文首）

| 门禁 | 证据 | 状态 |
|---|---|---|
| 全量 Go 测试（本机输入） | `GOWORK=off OWNER_MAS_PACKAGE=… PROVIDER_RC_PACKAGE=… PUBLISHER_INTERFACE_PACKAGE=… SR031_INTERFACE_PACKAGE=… go test ./... -count=1` → 全 PASS（含 tests/owner 的 `TEST_FIXTURE_ONLY` 派生输入、tests/provider 三组、tests/runtime/interop/golden） | PASS（本机，2026-12-01） |
| vet / Native build / WASM build | `go vet ./...` clean；`CGO_ENABLED=0 go build ./...`；`GOOS=js GOARCH=wasm go build ./cmd/skillc-wasm` | PASS（本机） |
| CI official inputs | 官方 CA-SL 1.6.0 资产 + 24 Golden + Python 互操作；Owner step 依赖 `OWNER_RELEASE_TOKEN`（未配置时 NOT_RUN） | CI success；Owner step NOT_RUN |
| CI integration acceptance | 全量 Go/vet、Native/WASM、CLI E2E、v1alpha5 parity、API2 Chromium parity + 跨仓 Publisher `/2` 消费 + SR-031 bridge 消费 + 跨生产者 loop + handoff 生成/上传 + Runtime fixture drift 前置 | CI success |
| 跨仓：Publisher 原生 `/2` 包消费 | `tests/provider/TestRealPublisherInterfacePackage`（pinned ca-client-tools 生成包） | 本机 + CI PASS |
| 跨仓：SR-031 bridge 消费 | `tests/provider/TestRealSR031SchemaOnlyPackage`（真实 3GPP bundle 本机；CI synthetic） | 本机 + CI PASS |
| 跨仓：跨生产者 loop | `TestCrossProducerAPIConsumerLoop`（Publisher + SR-031 同一 Skill） | 本机 + CI PASS |
| Compiler→Runtime handoff | CI artifact `compiler-api2-artifact-handoff`（provenance 固定 `COMPILER_COMMIT`）；Runtime CI `handoff-drift` PASS | 真实证据 |
| 独立复评 | #67/#69/#65×#66/#68/#72/#74/#75/#76/#78 的 Review 留痕（0 P1）；#77 关闭（私有仓不可检出） | 已记录 |

## 3. 发布前置条件（当前状态）

| # | 条件 | 状态 |
|---|---|---|
| 1 | **AC-013-03 A 组字段冻结**（`contextBindings[]`、`requestSchema`） | Gate A `APPROVE_FOR_READY`；Gate B `FROZEN`（PR #94 merged `deb3f31d`） |
| 2 | `contracts/2` 状态由 `FREEZE_CANDIDATE` → 冻结（含版本/$id 策略） | main 已为 `FROZEN`；五份 Schema、`$id`、`apiVersion` 不变；契约冻结不等于 Compiler Release |
| 3 | B 组字段（`scripts[]`/`evidenceGuarantees[]`）处置 | 建议保持 additive（见冻结输入包 §3） |
| 4 | Tag/Release 单独授权 | **未授权**（本轮不创建 tag/Release） |
| 5 | Next SR-013 同步冻结/发布结论 | 已启动 Next SR-013 §2/§5.5 同步（Next 文档 PR 单独留痕） |
| 6 | Release notes 与资产命名确定 | 未定（见 §4 建议） |
| 7 | Owner 门禁 CI 凭据（`OWNER_RELEASE_TOKEN`） | 未配置。Owner 正式资产消费 CI 为 `NOT_RUN`。本机 `TEST_FIXTURE_ONLY` 派生测试通过（22/22 binding、44 Schema exports），正式消费资格尚无 CI 证据。Publisher 1.6.0 尚未正式发布。Compiler 独立发布门禁没有 Owner CI 依赖。 |

## 3.1 发布流水线（已入仓，fail-closed）

`.github/workflows/compiler-3.0.0-release.yml` 已提供受保护的 Tag/Release 流水线；发布身份由 `scripts/release-identity.sh` 单点判定（fail-closed）：

- 触发：`v3.0.*` tag push，或 workflow_dispatch（`dry_run` 默认 true；`confirm_release` 仅在 dispatch 选择 `v3.0.0` tag ref 时可能生效）；
- 发布身份校验（任一不满足即拒绝并退出）：ref 必须是 `refs/tags/v3.0.0`（`^v[0-9]+\.[0-9]+\.[0-9]+$` 且等于 `RELEASE_TARGET_TAG`）；必须是 annotated tag 对象（lightweight tag 拒绝）；tag peel 后的 commit SHA 必须等于实际 checkout 的 SHA；
- 分支（含 main）上的 workflow_dispatch **永不发布**：即使 `dry_run=false, confirm_release=true` 也直接报错退出；非发布运行的资产版本恒为 `v3.0.0-dry-run`，不会被当成正式版本；
- 守卫：`contracts/2/contract-package.json.status != FROZEN` 时**拒绝发布**（dry-run 构建不依赖该状态、可独立执行）；contracts JSON 出现 digest/trust 字段时失败；资产级 `SHA256SUMS` 保留，契约内容不引入 digest/signature/trust；
- 正式发布路径仅有两条：推送 annotated `v3.0.0` tag，或在 `v3.0.0` tag ref 上 dispatch `dry_run=false, confirm_release=true`；两者都仍需独立授权；
- 发布前须在 GitHub Release 正文披露 Owner 正式资产消费 CI 为 `NOT_RUN` 及本机 `TEST_FIXTURE_ONLY` 证据范围。当前流水线内置正文缺少该披露。
- 回归检查：`scripts/test-release-identity.sh` 覆盖“main dispatch 试图发布→拒绝”“lightweight tag→拒绝”“tag/SHA 不一致→拒绝”“非 FROZEN→拒绝”“dry-run 恒用 `-dry-run` 标签”等条件，由 `.github/workflows/release-workflow-guard.yml` 在 PR 上执行；
- 契约状态已满足 FROZEN 发布前置；但当前仍 `NOT_RELEASED / RELEASE_NOT_AUTHORIZED`。dry-run 只构建/上传 workflow artifact，不创建 tag/Release。
- 本机已模拟验证：四平台 native 双构建字节一致、WASM + wasm_exec 生成、contracts zip 生成、digest guard 0 命中、资产级 checksum 生成。

## 4. 建议 Release 步骤骨架（仅在授权后执行）

1. 契约冻结已完成：main `contract-package.json.status=FROZEN`（PR #94 merge `deb3f31d`）；后续发布前按 §2 重新核对真实资产和授权门禁；
2. 版本与 tag：`v3.0.0`（annotated tag，指向最终 main SHA）；
3. 资产：
   - `skillc2` linux/amd64、windows/amd64、darwin/arm64（`CGO_ENABLED=0`，`-trimpath -buildvcs=false`）；
   - `skillc2.wasm` + `wasm_exec.js`（Go 版本与构建命令写入 release notes）；
   - `contracts-2.zip`（五份 Schema + contract-package + README + HANDOFF，逐字节来自 tag）；
   - `SHA256SUMS`（仅 **资产级** 校验和；Artifact/Interface Package 内容仍不得引入 digest 字段）；
4. Release notes：引用本资料 §2 验证矩阵、AC 状态（不得把 PARTIAL/BLOCKED 写成 PASS）、跨仓门禁与已知限制；
5. 发布后验证：从 tag 重新构建并重跑 §2 门禁；记录 run id 与 SHA。

## 5. 明确不声称

- 不声称 3.0.0 已发布；当前 main 的 API `/2` 契约状态为 `FROZEN`（PR #94 merge `deb3f31d`）；
- 不声称 AC-013-03/04/06/07 或 G0-06 通过；
- 不把 `FROZEN` 契约误称为已发布或已完成下游产品资格；
- 不创建 Tag/Release（需单独授权）。
