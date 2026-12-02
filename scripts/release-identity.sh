#!/usr/bin/env bash
# Resolve and authorize the Compiler 3.0.0 Tag/Release identity.
#
# This script is the single decision point for "may this run create a GitHub
# Release?". It is executed by
# .github/workflows/compiler-3.0.0-release.yml and exercised by
# scripts/test-release-identity.sh, so every release condition is testable
# without pushing a tag.
#
# Environment inputs:
#   GITHUB_EVENT_NAME    push | workflow_dispatch
#   GITHUB_REF           full ref, e.g. refs/tags/v3.0.0 or refs/heads/main
#   GITHUB_REF_NAME      short ref name; cross-checked against the tag ref
#   RELEASE_TARGET_TAG   the only tag that may be released (e.g. v3.0.0)
#   CONFIRM_RELEASE      workflow_dispatch input `confirm_release` (true|false)
#   DRY_RUN              workflow_dispatch input `dry_run` (true|false)
#   CONTRACT_STATUS      contracts/2/contract-package.json status (from the gate step)
#   GITHUB_OUTPUT        GitHub Actions output file (optional outside Actions)
#
# Outputs (written to GITHUB_OUTPUT and logged):
#   mode              tag | dry-run
#   tag               resolved tag ref name (dry-run runs use `<target>-dry-run`)
#   asset_version     version label for asset file names; never the formal
#                     version on a non-publishing run
#   tag_commit        peeled commit SHA of the validated annotated tag
#   head_sha          checked-out commit
#   contract_status   contract package status
#   publish_requested true when the event/inputs ask for a release
#   publish           true only when this run is authorized to create the Release
#
# Fail-closed rules (any violation exits non-zero, it is never a silent skip):
#   * A Release is created only from GITHUB_REF=refs/tags/<RELEASE_TARGET_TAG>.
#   * The tag must match ^vX.Y.Z$, equal RELEASE_TARGET_TAG, be an ANNOTATED tag
#     object, and peel to exactly the checked-out commit (SHA).
#   * Branch refs (including main) never publish, whatever the dispatch inputs.
#   * The contract status must be FROZEN on the publish path; a dry-run build is
#     still allowed before/without the freeze, but it never publishes.
#   * No run whose asset label is `<target>-dry-run` may publish, and a publish
#     run's asset label must be the formal target tag.

set -euo pipefail

fail() {
  printf '::error::%s\n' "$*"
  printf 'release identity REFUSED: %s\n' "$*" >&2
  exit 1
}

output_file="${GITHUB_OUTPUT:-}"
emit() {
  if [[ -n "${output_file}" ]]; then
    printf '%s=%s\n' "$1" "$2" >> "${output_file}"
  fi
}

event="${GITHUB_EVENT_NAME:-}"
ref="${GITHUB_REF:-}"
ref_name="${GITHUB_REF_NAME:-}"
target="${RELEASE_TARGET_TAG:-}"
contract_status="${CONTRACT_STATUS:-}"
confirm="${CONFIRM_RELEASE:-}"
dry_run="${DRY_RUN:-}"

[[ -n "${event}" ]] || fail "GITHUB_EVENT_NAME is not set; refusing to guess the release identity"
[[ -n "${ref}" ]] || fail "GITHUB_REF is not set; refusing to guess the release identity"
[[ -n "${target}" ]] || fail "RELEASE_TARGET_TAG is not set; refusing to guess the release version"
[[ -n "${contract_status}" ]] || fail "CONTRACT_STATUS is not set; the frozen-contract gate must run before the identity check"

head_sha="$(git rev-parse --verify HEAD 2>/dev/null)" \
  || fail "cannot resolve the checked-out commit (git rev-parse HEAD)"

# Classify the run. Only a tag ref may ever reach the publish path.
case "${event}" in
  push)
    [[ "${ref}" == refs/tags/* ]] \
      || fail "push events may only release from a tag ref, got '${ref}'"
    mode="tag"
    tag="${ref#refs/tags/}"
    ;;
  workflow_dispatch)
    if [[ "${ref}" == refs/tags/* ]]; then
      mode="tag"
      tag="${ref#refs/tags/}"
    else
      mode="dry-run"
      tag="${target}-dry-run"
    fi
    ;;
  *)
    fail "unsupported event '${event}': release runs are tag push or workflow_dispatch only"
    ;;
esac

if [[ "${mode}" == "tag" && -n "${ref_name}" && "${ref_name}" != "${tag}" ]]; then
  fail "GITHUB_REF_NAME '${ref_name}' does not match the tag ref '${tag}'"
fi

tag_commit=""
if [[ "${mode}" == "tag" ]]; then
  if [[ ! "${tag}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    fail "release tag must match vX.Y.Z, got '${tag}'"
  fi
  if [[ "${tag}" != "${target}" ]]; then
    fail "tag '${tag}' is not the current release target '${target}'; refusing to build or release it"
  fi
  tag_ref="refs/tags/${tag}"
  # actions/checkout can replace the local tag ref with the event commit.
  # Fetch the remote ref without writing to the local tag namespace.
  git fetch --no-tags origin "${tag_ref}" \
    || fail "cannot fetch release tag ref ${tag_ref} from origin"
  tag_object_sha="$(git rev-parse --verify --quiet FETCH_HEAD)" \
    || fail "cannot resolve fetched tag object for ${tag_ref}"
  tag_object_type="$(git cat-file -t "${tag_object_sha}" 2>/dev/null)" \
    || fail "cannot read tag object ${tag_object_sha} for ${tag_ref}"
  if [[ "${tag_object_type}" != "tag" ]]; then
    fail "tag '${tag}' must be an annotated tag object, got object type '${tag_object_type}'"
  fi
  tag_commit="$(git rev-parse --verify --quiet "${tag_object_sha}^{commit}")" \
    || fail "tag '${tag}' does not peel to a commit"
  if [[ "${tag_commit}" != "${head_sha}" ]]; then
    fail "tag '${tag}' points to commit ${tag_commit} but the checkout is ${head_sha}"
  fi
fi

# Decide whether this run was asked to publish. A branch dispatch can never
# publish: its ref is re-checked below even when the inputs request a release.
publish_requested=false
case "${event}" in
  push)
    publish_requested=true
    ;;
  workflow_dispatch)
    if [[ "${confirm}" == "true" && "${dry_run}" != "true" ]]; then
      publish_requested=true
    fi
    ;;
esac

publish=false
if [[ "${publish_requested}" == "true" ]]; then
  if [[ "${mode}" != "tag" ]]; then
    fail "workflow_dispatch on '${ref}' requested a Release, but a Release may only be created from the ${target} tag ref; branch runs are dry-run only"
  fi
  if [[ "${tag_commit}" != "${head_sha}" ]]; then
    fail "release identity is not anchored to the checkout"
  fi
  if [[ "${contract_status}" != "FROZEN" ]]; then
    fail "refusing to publish ${tag}: contracts status is ${contract_status}, not FROZEN"
  fi
  publish=true
fi

# Dry-run runs carry a non-release version label so a dry-run can never be
# mistaken for the formal v3.0.0 release.
asset_version="${tag}"
if [[ "${publish}" != "true" ]]; then
  asset_version="${target}-dry-run"
  [[ "${asset_version}" != "${target}" ]] \
    || fail "internal error: dry-run asset label equals the formal release target"
  printf '::notice::dry-run: %s on %s; assets are built and verified with label %s, no tag and no GitHub Release are created\n' \
    "${event}" "${ref}" "${asset_version}"
else
  [[ "${asset_version}" == "${target}" ]] \
    || fail "publishing asset label ${asset_version} is not the formal release target ${target}"
  printf '::notice::release authorized: %s (annotated tag on %s); contracts status %s\n' \
    "${tag}" "${head_sha}" "${contract_status}"
fi

emit "mode" "${mode}"
emit "tag" "${tag}"
emit "asset_version" "${asset_version}"
emit "tag_commit" "${tag_commit}"
emit "head_sha" "${head_sha}"
emit "contract_status" "${contract_status}"
emit "publish_requested" "${publish_requested}"
emit "publish" "${publish}"

printf 'release identity: mode=%s tag=%s asset_version=%s publish=%s publish_requested=%s head=%s tag_commit=%s contract_status=%s\n' \
  "${mode}" "${tag}" "${asset_version}" "${publish}" "${publish_requested}" \
  "${head_sha}" "${tag_commit:-none}" "${contract_status}"
