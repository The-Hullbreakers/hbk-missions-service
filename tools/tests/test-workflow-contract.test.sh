#!/usr/bin/env bash
# Recognized test entrypoint for the repository workflow contract suite.
set -euo pipefail

cd "$(dirname "$0")/../.."
exec bash tools/test-workflow-contract.sh
