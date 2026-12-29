#!/usr/bin/env bash
#
# Copyright (C) 2015 The Gravitee team (http://gravitee.io)
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#         http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Writes to <dir> the APIM Automation OAS at the head of an APIM branch (master, 4.14.x), as a running APIM serves it:
#   sources/apim.yaml      the core spec of the branch
#   sources/<module>.yaml  the Automation fragment of each Gamma module the branch's distribution pom pins, at that tag
#   openapi.yaml           their merge by common/cmd/mergespec, core first, then the modules in name order
#
# Usage: hack/scripts/sync-apim-oas.sh <apim-branch> <dir>
#
# The distribution pom is the only list of modules: a pinned tag without a fragment adds nothing, a pinned tag that
# does not exist fails the sync. Everything is read through the GitHub API, so the sync needs a gh login (or GH_TOKEN)
# that reads the private gravitee-gamma-module-* repositories.

set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: $0 <apim-branch> <dir>" >&2
  exit 2
fi

REF=$1
DIR=$2
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

APIM_REPO=gravitee-io/gravitee-api-management
CORE_SPEC=gravitee-apim-rest-api/gravitee-apim-rest-api-automation/gravitee-apim-rest-api-automation-rest/src/main/resources/open-api.yaml
DISTRIBUTION_POM=gravitee-apim-distribution/pom.xml
FRAGMENT=src/main/resources/openapi/openapi-automation.yaml

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# Write to $4 the file $2 of repository $1 at ref $3. Return 1 when GitHub has no such file at that ref, and fail the
# sync on any other error, so an unreachable module is never mistaken for one without a fragment.
fetch() {
  local repo=$1 path=$2 ref=$3 out=$4
  if gh api -H "Accept: application/vnd.github.raw" "repos/$repo/contents/$path?ref=$ref" > "$out" 2> "$TMP/error"; then
    return 0
  fi
  if grep -q 'HTTP 404' "$TMP/error"; then
    return 1
  fi
  cat "$TMP/error" >&2
  exit 1
}

# Succeed when repository $1 has the tag $2, and fail the sync on any error but a 404.
has_tag() {
  local repo=$1 tag=$2
  if gh api "repos/$repo/git/ref/tags/$tag" --silent 2> "$TMP/error"; then
    return 0
  fi
  if grep -q 'HTTP 404' "$TMP/error"; then
    return 1
  fi
  cat "$TMP/error" >&2
  exit 1
}

mkdir -p "$TMP/out/sources"

if ! fetch "$APIM_REPO" "$CORE_SPEC" "$REF" "$TMP/out/sources/apim.yaml"; then
  echo "$APIM_REPO has no $CORE_SPEC at $REF" >&2
  exit 1
fi
if ! fetch "$APIM_REPO" "$DISTRIBUTION_POM" "$REF" "$TMP/pom.xml"; then
  echo "$APIM_REPO has no $DISTRIBUTION_POM at $REF" >&2
  exit 1
fi

# One "<module> <version>" line per <gravitee-gamma-module-<module>.version> property of the distribution pom.
grep -oE '<gravitee-gamma-module-[a-z0-9-]+\.version>[^<]+' "$TMP/pom.xml" \
  | sed -E 's#^<gravitee-gamma-module-([a-z0-9-]+)\.version>#\1 #' \
  | sort > "$TMP/pins" || true
if [[ ! -s "$TMP/pins" ]]; then
  echo "$DISTRIBUTION_POM pins no Gamma module at $REF" >&2
  exit 1
fi

SOURCES=(sources/apim.yaml)
while read -r module version; do
  repo="gravitee-io/gravitee-gamma-module-$module"
  if ! has_tag "$repo" "$version"; then
    echo "$repo has no tag $version, which $DISTRIBUTION_POM pins at $REF" >&2
    exit 1
  fi
  if fetch "$repo" "$FRAGMENT" "$version" "$TMP/out/sources/$module.yaml"; then
    echo "  $module $version: Automation fragment"
    SOURCES+=("sources/$module.yaml")
  else
    rm -f "$TMP/out/sources/$module.yaml"
    echo "  $module $version: no Automation fragment"
  fi
done < "$TMP/pins"

# mergespec names its inputs in the header it writes: run it from the output, so they read sources/<name>.yaml.
go build -C "$ROOT/common" -o "$TMP/mergespec" ./cmd/mergespec
(cd "$TMP/out" && "$TMP/mergespec" "${SOURCES[@]}" openapi.yaml)

# Replace sources/ whole, so a module the pom no longer pins, or whose tag has no fragment, leaves no file behind.
mkdir -p "$DIR"
rm -rf "$DIR/sources"
cp -R "$TMP/out/sources" "$DIR/sources"
cp "$TMP/out/openapi.yaml" "$DIR/openapi.yaml"
