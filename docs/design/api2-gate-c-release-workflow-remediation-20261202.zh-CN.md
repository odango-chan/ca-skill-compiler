# Gate C Release Workflow 整改记录（Compiler 3.0.0 / API `/2`）

> 状态：**WORKFLOW_REMEDIATED / NOT_RELEASED / RELEASE_NOT_AUTHORIZED**。
> 本记录描述 Gate C 发布门禁的 workflow 整改，不创建 Tag、不发布 Release、不修改 main、不改变 `/2` 契约内容。

## 1. 基线（固定）

| 项 | 值 |
|---|---|
| Base | `main@eecad1d01dc4ff40acdcb0f11c62f834e5f48946`（Gate B Freeze PR #94 merge `deb3f31d…` 之后的 post-merge sync #95） |
| PR Head | 本 PR 最终 head；exact-head SHA 与 CI run 记录固定在 PR 描述与最终评论（文档无法自引用自身提交的 SHA） |
| 契约状态 | `contracts/2/contract-package.json.status=FROZEN`（Head 上不变） |
| 发布目标 | `v3.0.0`（annotated tag） |

## 2. 问题（整改前）

`.github/workflows/compiler-3.0.0-release.yml` 的 release identity 解析：

- Tag push：使用 `GITHUB_REF_NAME`；
- 非 Tag ref：硬编码 `v3.0.0-dry-run`；
- 发布条件：`(inputs.confirm_release == true && inputs.dry_run != true) || github.event_name == 'push'`。

Gate B 将契约状态改为 `FROZEN` 后，从 main/branch 手动 dispatch `dry_run=false, confirm_release=true` 会通过 FROZEN 门禁并创建 **`v3.0.0-dry-run` Release**：release identity 未与正式 Tag 绑定，dry-run 版本可被当作正式版本发布。

## 3. 整改

单点判定：新增 `scripts/release-identity.sh`，workflow 以 `bash scripts/release-identity.sh` 调用；发布条件只在该脚本内计算，任何违反都以 `::error::` + 非零退出 fail-closed。

| # | 条件 | 整改后行为 |
|---|---|---|
| 1 | 正式 Tag 触发 | 仅 `refs/tags/v3.0.0`，且 tag 名匹配 `^v[0-9]+\.[0-9]+\.[0-9]+$`、等于 `RELEASE_TARGET_TAG`，才可能发布；`v3.0.*` 触发但非目标 tag 失败退出 |
| 2 | Tag 对象类型 | 必须为 annotated tag 对象（`git cat-file -t` = `tag`）；lightweight tag 失败退出 |
| 3 | Tag↔Checkout SHA | tag peel 后的 commit SHA 必须等于 `git rev-parse HEAD`，且 `GITHUB_REF_NAME` 与 tag ref 一致 |
| 4 | 分支 dispatch | `refs/heads/*` 上的 dispatch 永不发布；`confirm_release=true, dry_run=false` 直接失败退出；其余组合只做 dry-run |
| 5 | 发布目标 | 发布运行的资产标签必须是 `v3.0.0`；非发布运行的资产标签恒为 `v3.0.0-dry-run`，并在 publish 前二次断言 |
| 6 | FROZEN 门禁 | `status != FROZEN` 时发布路径拒绝（非零退出）；dry-run 仍可独立构建 |
| 7 | Dry-run 独立性 | dry-run 只构建/校验/上传 workflow artifact，不创建 Tag、不创建 Release |
| 8 | 资产与契约 | 保留资产级 `SHA256SUMS` 与 contracts JSON digest/trust 守卫；不向 `/2` 契约内容引入 digest/signature/trust 字段 |

Touched files:

- `.github/workflows/compiler-3.0.0-release.yml`：identity 改由脚本单点判定；publish 步骤条件改为 `steps.identity.outputs.publish == 'true'`，发布前二次断言 tag / asset version / SHA / FROZEN，并使用 `gh release create --verify-tag`；
- `scripts/release-identity.sh`：新增，发布身份与授权判定；
- `scripts/test-release-identity.sh`：新增，发布条件回归；
- `.github/workflows/release-workflow-guard.yml`：新增，PR 上执行回归脚本；
- `docs/releases/ca-skill-compiler-v3.0.0-readiness.zh-CN.md` §3.1、`docs/design/api2-authorization-decision-dossier-20261201.zh-CN.md` Gate C 行：同步修正描述；
- 本记录。

未修改：`contracts/2/**`、任意 Go 源码、Provider / SR-031 发布流程、main。

## 4. 回归检查

`bash scripts/test-release-identity.sh` 用真实临时 Git 仓库执行真实判定脚本，覆盖 16 个用例：

- `dispatch-main-confirm-release-refused`：main dispatch + `dry_run=false, confirm_release=true` → 拒绝（本记录 §2 缺陷的回归）；
- `tag-push-annotated-publishes` / `dispatch-tag-ref-confirmed-publishes`：两条正式路径；
- `tag-push-lightweight-refused`、`tag-push-wrong-target-refused`、`tag-push-malformed-refused`、`tag-push-sha-mismatch-refused`、`push-branch-ref-refused`、`tag-ref-name-mismatch-refused`、`unsupported-event-refused`、`missing-contract-status-refused`、`missing-release-target-refused`：fail-closed；
- `tag-push-not-frozen-refused`：非 FROZEN 拒绝发布；
- dry-run 用例断言资产标签恒为 `v3.0.0-dry-run` 且 `publish` 从不为 `true`。

CI：`.github/workflows/release-workflow-guard.yml` 在相关 PR 上执行该脚本；exact-head CI（含既有 official-inputs / integration acceptance / docs integrity）结果固定在 PR 描述与最终评论。

## 5. 边界与不声称

- 未创建 Tag、未发布 GitHub Release；未修改 main；未绕过任何 GitHub 规则（该仓库当前 main 未配置 branch protection / ruleset，本 PR 也未新增）；
- 未设置或读取用户 Secret（publish 分支仅使用 GitHub Actions 自带的 `secrets.GITHUB_TOKEN`）；
- 未修改 Provider 2.0.0 或 SR-031 发布流程；
- 不声称 Compiler 3.0.0 已发布、不声称 AC/G0-06 通过、不声称 dry-run 等于发布；
- 正式发布仍需独立授权；授权后两条正式路径（annotated `v3.0.0` tag push，或 `v3.0.0` tag ref 上的 dispatch）各自留 run 记录。
