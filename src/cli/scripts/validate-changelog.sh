#!/usr/bin/env bash
set -euo pipefail

# validate-changelog.sh [version]
#   version: e.g. "0.3.0" or "0.3.0-rc.1"; 省略时取 Cargo.toml 的 version。
#   Validates CHANGELOG.md exists and contains an entry for the version.
#   Looks for "## [version]" header.
#
#   （对齐 qtcloud-devops/src/cli/scripts/validate-changelog.sh）

if [ $# -gt 1 ]; then
  echo "usage: validate-changelog.sh [version]" >&2
  exit 1
fi

if [ $# -eq 1 ]; then
  VERSION="$1"
else
  VERSION=$(grep '^version = ' Cargo.toml | head -1 | sed 's/version = "\(.*\)"/\1/')
  [ -n "$VERSION" ] || { echo "cannot read version from Cargo.toml" >&2; exit 1; }
fi
CHANGELOG="CHANGELOG.md"

if [ ! -f "$CHANGELOG" ]; then
  echo "CHANGELOG.md not found" >&2
  exit 1
fi

MARKER="## [$VERSION]"
if ! grep -Fq "$MARKER" "$CHANGELOG"; then
  echo "CHANGELOG.md missing entry for version $VERSION" >&2
  exit 1
fi
