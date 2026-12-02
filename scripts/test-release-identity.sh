#!/usr/bin/env bash
# Regression checks for scripts/release-identity.sh.
#
# The checks run the real release-identity decision logic against throwaway Git
# repositories. They prove, without pushing a tag or creating a Release, that:
#
#   * a workflow_dispatch on main/branch NEVER publishes, even with
#     dry_run=false + confirm_release=true (the historical release bug);
#   * a Release is possible only from the annotated v3.0.0 tag ref;
#   * lightweight tags, wrong tags, malformed tags, tag/SHA mismatches and a
#     non-FROZEN contract package are all refused fail-closed;
#   * dry-run runs always carry the `<target>-dry-run` asset label.
#
# Run from the repository root: bash scripts/test-release-identity.sh

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
subject="${root}/scripts/release-identity.sh"
[[ -f "${subject}" ]] || { echo "FAIL: missing ${subject}" >&2; exit 1; }

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

passed=0
failed=0
sequential=0

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  failed=$((failed + 1))
}

make_repo() {
  local dir="$1" status="$2"
  git init -q --initial-branch=main "${dir}"
  git -C "${dir}" config user.email "release-identity@example.invalid"
  git -C "${dir}" config user.name "release identity test"
  git -C "${dir}" config commit.gpgsign false
  git -C "${dir}" config tag.gpgsign false
  git -C "${dir}" remote add origin .
  mkdir -p "${dir}/contracts/2"
  printf '{"status":"%s"}\n' "${status}" > "${dir}/contracts/2/contract-package.json"
  printf 'seed\n' > "${dir}/seed.txt"
  git -C "${dir}" add -A
  git -C "${dir}" commit -q -m "initial commit"
}

next_out() {
  sequential=$((sequential + 1))
  printf '%s/out.%02d\n' "${work}" "${sequential}"
}

# run_identity <repo> <out> [ENV=VALUE ...]
run_identity() {
  local repo="$1" out="$2"
  shift 2
  ( cd "${repo}" && env GITHUB_OUTPUT="${out}" "$@" bash "${subject}" )
}

# expect_publish <case> <repo> <expected-asset-version> [ENV=VALUE ...]
expect_publish() {
  local name="$1" repo="$2" expected_asset="$3"
  shift 3
  local out log rc=0
  out="$(next_out)"
  log="${out}.log"
  : > "${out}"
  run_identity "${repo}" "${out}" "$@" > "${log}" 2>&1 || rc=$?
  if [[ "${rc}" -ne 0 ]]; then
    fail "${name}: expected an authorized publish, got exit ${rc}"
    sed 's/^/    /' "${log}" >&2
    return 0
  fi
  if ! grep -qx 'publish=true' "${out}"; then
    fail "${name}: expected publish=true"
    grep '^publish' "${out}" >&2 || true
    return 0
  fi
  if ! grep -qx "asset_version=${expected_asset}" "${out}"; then
    fail "${name}: expected asset_version=${expected_asset}"
    grep '^asset_version' "${out}" >&2 || true
    return 0
  fi
  passed=$((passed + 1))
}

# expect_dry_run <case> <repo> [ENV=VALUE ...]
expect_dry_run() {
  local name="$1" repo="$2"
  shift 2
  local out log rc=0
  out="$(next_out)"
  log="${out}.log"
  : > "${out}"
  run_identity "${repo}" "${out}" "$@" > "${log}" 2>&1 || rc=$?
  if [[ "${rc}" -ne 0 ]]; then
    fail "${name}: expected a dry-run success, got exit ${rc}"
    sed 's/^/    /' "${log}" >&2
    return 0
  fi
  if grep -qx 'publish=true' "${out}"; then
    fail "${name}: dry-run must never emit publish=true"
    return 0
  fi
  if ! grep -qx 'asset_version=v3.0.0-dry-run' "${out}"; then
    fail "${name}: dry-run must use the v3.0.0-dry-run asset label"
    grep '^asset_version' "${out}" >&2 || true
    return 0
  fi
  passed=$((passed + 1))
}

# expect_refused <case> <repo> <expected-error-substring|-> [ENV=VALUE ...]
expect_refused() {
  local name="$1" repo="$2" expected="$3"
  shift 3
  local out log rc=0
  out="$(next_out)"
  log="${out}.log"
  : > "${out}"
  run_identity "${repo}" "${out}" "$@" > "${log}" 2>&1 || rc=$?
  if [[ "${rc}" -eq 0 ]]; then
    fail "${name}: expected a fail-closed refusal, got success"
    return 0
  fi
  if grep -qx 'publish=true' "${out}"; then
    fail "${name}: refused run still emitted publish=true"
    return 0
  fi
  if ! grep -q '::error::' "${log}"; then
    fail "${name}: refusal must emit a GitHub Actions ::error::"
    sed 's/^/    /' "${log}" >&2
    return 0
  fi
  if [[ "${expected}" != "-" ]] && ! grep -qF -- "${expected}" "${log}"; then
    fail "${name}: refusal reason does not mention '${expected}'"
    sed 's/^/    /' "${log}" >&2
    return 0
  fi
  passed=$((passed + 1))
}

frozen_repo="$(mktemp -d "${work}/frozen.XXXXXX")"
make_repo "${frozen_repo}" "FROZEN"
git -C "${frozen_repo}" tag -a v3.0.0 -m "annotated v3.0.0 release tag"

checkout_repo="${work}/checkout"
git clone -q "${frozen_repo}" "${checkout_repo}"
# Reproduce actions/checkout's fallback fetch into the local tag namespace.
git -C "${checkout_repo}" fetch -q --no-tags origin '+HEAD:refs/tags/v3.0.0'
[[ "$(git -C "${checkout_repo}" cat-file -t refs/tags/v3.0.0)" == commit ]]

lightweight_repo="$(mktemp -d "${work}/lightweight.XXXXXX")"
make_repo "${lightweight_repo}" "FROZEN"
git -C "${lightweight_repo}" tag v3.0.0

wrong_target_repo="$(mktemp -d "${work}/wrong-target.XXXXXX")"
make_repo "${wrong_target_repo}" "FROZEN"
git -C "${wrong_target_repo}" tag -a v3.0.1 -m "annotated v3.0.1 tag"

malformed_repo="$(mktemp -d "${work}/malformed.XXXXXX")"
make_repo "${malformed_repo}" "FROZEN"
git -C "${malformed_repo}" tag -a v3.0 -m "annotated v3.0 tag"

mismatch_repo="$(mktemp -d "${work}/mismatch.XXXXXX")"
make_repo "${mismatch_repo}" "FROZEN"
git -C "${mismatch_repo}" tag -a v3.0.0 -m "annotated v3.0.0 tag"
printf 'later\n' > "${mismatch_repo}/later.txt"
git -C "${mismatch_repo}" add later.txt
git -C "${mismatch_repo}" commit -q -m "later commit"

not_frozen_repo="$(mktemp -d "${work}/not-frozen.XXXXXX")"
make_repo "${not_frozen_repo}" "FREEZE_CANDIDATE"
git -C "${not_frozen_repo}" tag -a v3.0.0 -m "annotated v3.0.0 tag"

# 1. The formal path: an annotated v3.0.0 tag pushed on a FROZEN contract.
expect_publish "tag-push-annotated-publishes" "${frozen_repo}" "v3.0.0" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

expect_publish "tag-push-checkout-rewrote-local-tag" "${checkout_repo}" "v3.0.0" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN
[[ "$(git -C "${checkout_repo}" cat-file -t refs/tags/v3.0.0)" == commit ]]

# 2. The manual path: dispatch ON the v3.0.0 tag ref with explicit confirmation.
expect_publish "dispatch-tag-ref-confirmed-publishes" "${frozen_repo}" "v3.0.0" \
  GITHUB_EVENT_NAME=workflow_dispatch \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN \
  DRY_RUN=false \
  CONFIRM_RELEASE=true

expect_refused "tag-push-missing-remote-tag-refused" "${wrong_target_repo}" "cannot fetch release tag ref" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 3. Dry-run on a tag ref never publishes and never uses the formal version.
expect_dry_run "dispatch-tag-ref-dry-run-does-not-publish" "${frozen_repo}" \
  GITHUB_EVENT_NAME=workflow_dispatch \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN \
  DRY_RUN=true \
  CONFIRM_RELEASE=false

# 4. Dry-run on main is independent and never publishes.
expect_dry_run "dispatch-main-default-dry-run" "${frozen_repo}" \
  GITHUB_EVENT_NAME=workflow_dispatch \
  GITHUB_REF=refs/heads/main \
  GITHUB_REF_NAME=main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN \
  DRY_RUN=true \
  CONFIRM_RELEASE=false

# 5. THE REGRESSION: dispatch on main asking for a real release must be refused.
expect_refused "dispatch-main-confirm-release-refused" "${frozen_repo}" "tag ref" \
  GITHUB_EVENT_NAME=workflow_dispatch \
  GITHUB_REF=refs/heads/main \
  GITHUB_REF_NAME=main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN \
  DRY_RUN=false \
  CONFIRM_RELEASE=true

# 6. Dispatch on main with explicit confirmation but dry_run=true stays dry-run.
expect_dry_run "dispatch-main-confirm-with-dry-run-stays-dry" "${frozen_repo}" \
  GITHUB_EVENT_NAME=workflow_dispatch \
  GITHUB_REF=refs/heads/main \
  GITHUB_REF_NAME=main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN \
  DRY_RUN=true \
  CONFIRM_RELEASE=true

# 7. Lightweight tags are refused (release tags must be annotated).
expect_refused "tag-push-lightweight-refused" "${lightweight_repo}" "annotated tag object" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 8. A tag other than the current release target is refused.
expect_refused "tag-push-wrong-target-refused" "${wrong_target_repo}" "not the current release target" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.1 \
  GITHUB_REF_NAME=v3.0.1 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 9. A non vX.Y.Z tag is refused.
expect_refused "tag-push-malformed-refused" "${malformed_repo}" "vX.Y.Z" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0 \
  GITHUB_REF_NAME=v3.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 10. The tag commit must equal the checkout SHA.
expect_refused "tag-push-sha-mismatch-refused" "${mismatch_repo}" "checkout is" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 11. A non-FROZEN contract package fails the publish path closed.
expect_refused "tag-push-not-frozen-refused" "${not_frozen_repo}" "not FROZEN" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FREEZE_CANDIDATE

# 12. A tag push that somehow carries a branch ref is refused defensively.
expect_refused "push-branch-ref-refused" "${frozen_repo}" "tag ref" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/heads/main \
  GITHUB_REF_NAME=main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 13. The short ref name must agree with the tag ref.
expect_refused "tag-ref-name-mismatch-refused" "${frozen_repo}" "does not match" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 14. An unsupported event is refused.
expect_refused "unsupported-event-refused" "${frozen_repo}" "unsupported event" \
  GITHUB_EVENT_NAME=schedule \
  GITHUB_REF=refs/heads/main \
  RELEASE_TARGET_TAG=v3.0.0 \
  CONTRACT_STATUS=FROZEN

# 15. The frozen-contract gate must have run before the identity check.
expect_refused "missing-contract-status-refused" "${frozen_repo}" "CONTRACT_STATUS" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  RELEASE_TARGET_TAG=v3.0.0

# 16. The release target must be provided explicitly.
expect_refused "missing-release-target-refused" "${frozen_repo}" "RELEASE_TARGET_TAG" \
  GITHUB_EVENT_NAME=push \
  GITHUB_REF=refs/tags/v3.0.0 \
  GITHUB_REF_NAME=v3.0.0 \
  CONTRACT_STATUS=FROZEN

if [[ "${failed}" -ne 0 ]]; then
  printf 'release identity regression: %d passed, %d FAILED\n' "${passed}" "${failed}" >&2
  exit 1
fi
printf 'release identity regression: %d cases passed\n' "${passed}"
