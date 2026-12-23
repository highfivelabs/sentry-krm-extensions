#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Regenerate types.yaml, config/crds, config/rbac's rules for the kinds and
# zz_generated.report.md from the pinned specs. RUNTIME is a krm-rest-runtime checkout (default: ../krm-rest-runtime).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd) root=$(cd "$here/../.." && pwd)
"$here/fetch-specs.sh"
# Beside vendor.yaml, whose spec paths are relative to it.
expanded="$here/vendor.expanded.yaml"
# Apply the API-only extension to a copy of the pinned generator.
# Temporary: HFL-1640 moves it into krm-rest-runtime and deletes the patch.
generator=$(mktemp -d)
trap 'rm -rf "$expanded" "$generator"' EXIT
python3 "$here/updatefields.py" "$here/vendor.yaml" "$expanded"
cp "${RUNTIME:-$root/../krm-rest-runtime}"/gen/*.py "$generator/"
patch -s -f -F 0 -d "$generator" -p1 < "$here/api-kinds.patch"
# overrides.protect (deletion protection) and overrides.leaveOut (a field that
# is not made a spec field): also HFL-1640.
patch -s -f -F 0 -d "$generator" -p1 < "$here/protect-and-leave-out.patch"
python3 "$generator/krmgen.py" "$expanded" "$root"
python3 "$root/hack/handwritten/merge.py" "$root"
python3 "${RUNTIME:-$root/../krm-rest-runtime}/gen/examples.py" "$root"
python3 "$here/rbac.py" "$root"
