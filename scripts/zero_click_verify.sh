#!/usr/bin/env bash
# Zero-click: no prompts, no flags required. Exit 0 only if all checks pass.
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash scripts/verify_all.sh
