# Compiler API `/2` Gate B 冻结提议记录

> **PROPOSAL_OPEN：仅本 PR 分支提议状态转换。未合并前 main 仍为 `FREEZE_CANDIDATE`。**
> 本记录不是 main 已冻结声明，不授权 Tag/Release，也不代表产品验收。

## 固定基线与复核

- Compiler main：`a31f3718a4db44dfde75e22b821acd3afe3b267b`（PR #92 merge）。
- Runtime main：`f193039e666772b98f3aae2232ee9894a3ea5ee3`（PR #187 merge）。
- Gate B Compiler review：[6145386343](https://github.com/odango-chan/ca-skill-compiler/pull/92#pullrequestreview-6145386343)，`READY_FOR_FREEZE`。
- Gate B Runtime review：[6145386829](https://github.com/odango-chan/ca-runtime/pull/187#pullrequestreview-6145386829)，`READY_FOR_FREEZE`。
- 汇总报告：[Issue #62 comment 7336234142](https://github.com/odango-chan/ca-skill-compiler/issues/62#issuecomment-7336234142)。

#92 → #187 已串行合并。两仓 review 均由唯一维护者账号以 COMMENT 留痕，不是 GitHub 原生 `APPROVED`。仓库所有者授权本轮单维护者例外；使用 GitHub 正常合并接口，没有管理员绕过或伪造 Reviewer。该例外仅适用于本轮集成。

## 冻结范围（本 PR 提议）

- 五份 Schema、`contract-package.json`、README、PROVIDER-HANDOFF。
- 保持 `version=3.0.0`、`apiFamily=2`、`languageTarget=connectionagent.io/v1.6.0`。
- 五个 `apiVersion`、五个 Schema `$id` 和 Schema 字段集合均不改变。
- 不增加 digest、checksum、signature、trust registry 或 `x-` 扩展通道。
- B 组 `scripts[]` / `evidenceGuarantees[]` 只保留当前 additive wire 形状；Script 执行与 Evidence 业务语义不在本次冻结范围。
- OAS3 Source Bundle kind 继续留待 SR-031。

本 PR 分支提议将 `contract-package.json.status` 改为 `FROZEN`，同步 README / PROVIDER-HANDOFF 状态行，并将 `contract_package_test.go` 状态守卫改为 `FROZEN`。**合并前不影响 main；main 仍为 `FREEZE_CANDIDATE`。**

## Gate B 冻结输入 SHA-256

以下是 Gate B 复核固定输入：Compiler #92 Head `a376c4bdae5c93462685b1685173ef7f972a358a`。五份 Schema 在本 PR 中保持原字节不变；package / README / HANDOFF 的值为状态转换前基线哈希。

| 文件 | SHA-256（转换前） |
|---|---|
| `contract-package.json` | `12ca5d188945eac8547c50afeaf9cded2e64018a8a46c087a5b5faa4543b323a` |
| `build-request.schema.json` | `a294bb4dde445f748d3fbe5e4454507d1b44b169d8f7907c7f2704831af31514` |
| `build-result.schema.json` | `6a1d26e4d2cdfc774e703ae0ebfd5885fb2eaf10b2cad2526083921742e8fb69` |
| `dependency-inspection.schema.json` | `62a579e5df7a89605c883ba6e394c3c7686682249ee3b1c0c2d43b95e71e0f8d` |
| `artifact-manifest.schema.json` | `75df7d2a3da4a1fa650352860275486e7cb68e71e44e2fdc0abe0988572f86cc` |
| `interface-package.schema.json` | `b523d6e3fae04ed84d3b11ae6b0b16ed4a15738a180271b4da4b3927c0773f20` |
| `README.md` | `b6be6d198604374953b7827b565d5b9965bc01d8f8b343b674535c5d60c684a8` |
| `PROVIDER-HANDOFF.md` | `b026c2fd791f2b60f7dc3a17a3a21789f8572f33101d975a38262ace0d5cdfe0` |

## 保留的 P2 / 未执行项

- Runtime B 组 Evidence 仍主要做形状校验；Script Schema 校验弱于 Compiler。
- G.4 显式空 `schemaId`：Compiler / Runtime 接受，但 JSON Schema `minLength:1` 不接受。
- 部分 `maxItems/maxLength` 尚未完整实施；no-digest 负测覆盖偏窄。
- Compiler official-inputs 的 MAS Owner package consumption step 为 skipped / NOT_RUN，不计 CI PASS。
- Runtime 全仓 build/vet 因私有 `nodus` 依赖未执行；consumer 测试、Ubuntu/Windows consumer-gate 与 handoff-drift 有成功证据。

## 本 PR 不执行

- 不合并本 Freeze PR；不将 main 标记为 `FROZEN`。
- 不创建 Tag/Release；不启动 Gate C–G。
- 不修改 Next SR-013；Freeze PR 最终复核并另行授权合并后再回填 §2/§5.5。
- 不把 `READY_FOR_FREEZE` 升级为 AC-013-03 PASS 或产品验收。

本 PR 保持 OPEN / Draft；最终 Head 需 exact-head CI 与定向复核通过，并另行授权后方可合并。
