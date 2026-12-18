#!/usr/bin/env bash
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

# Puts a pull request's committed OAS files in the work tree and the index, so the OAS checks of the checked-out code
# compare them with upstream. PR_REF is the pull request's head commit. This script takes only the OAS files and the
# upstream branch and ref values of the Makefile from that commit, as data, and runs nothing from it. The branch whose
# config and scripts the pipeline runs is set in verify-oas.mjs. With no PR_REF (the daily check), the checked-out files
# are used. The values go to BASH_ENV, read by later CircleCI steps, and override the Makefile's ?= defaults.

set -euo pipefail

OAS_FILES=(am-sdk/openapi/openapi.yaml apim-sdk/openapi/openapi.yaml)
# Holds one source per Gamma module the APIM branch pins, so it is taken whole.
APIM_OAS_DIR=apim-sdk/openapi
OAS_VARS=(AM_OAS_BRANCH APIM_REF)

if [[ -z "${PR_REF:-}" ]]; then
  echo "No pull request commit: checking the OAS files of $(git rev-parse --short HEAD)"
  exit 0
fi

if [[ ! "$PR_REF" =~ ^[0-9a-f]{40}$ ]]; then
  echo "PR_REF must be a full commit SHA (40 lowercase hex characters)" >&2
  exit 1
fi

git fetch --quiet --no-tags origin "$PR_REF"

# The check reads these files, so each one must be a regular file, not a symbolic link.
tree=$(git ls-tree -r "$PR_REF" -- "${OAS_FILES[@]}" "$APIM_OAS_DIR")
for file in "${OAS_FILES[@]}"; do
  if ! grep -q $'\t'"$file\$" <<<"$tree"; then
    echo "$PR_REF has no $file" >&2
    exit 1
  fi
done
if irregular=$(grep -v '^100644 ' <<<"$tree"); then
  echo "OAS files must be regular files with mode 100644 in $PR_REF, found:" >&2
  echo "$irregular" >&2
  exit 1
fi
# Removed first: a source the pull request deletes must not stay behind.
rm -rf "$APIM_OAS_DIR"
git checkout "$PR_REF" -- "${OAS_FILES[@]}" "$APIM_OAS_DIR"

makefile=$(git show "$PR_REF:Makefile")
for var in "${OAS_VARS[@]}"; do
  value=$(sed -n -E "s#^${var} \?= ([A-Za-z0-9._/-]+)\$#\1#p" <<<"$makefile")
  if [[ -z "$value" || "$value" == *$'\n'* ]]; then
    echo "The Makefile of $PR_REF has no single '${var} ?= <value>' line with [A-Za-z0-9._/-] only" >&2
    exit 1
  fi
  echo "${var}=${value}"
  echo "export ${var}=${value}" >>"${BASH_ENV:-/dev/null}"
done

echo "Checking the OAS files of $PR_REF"
