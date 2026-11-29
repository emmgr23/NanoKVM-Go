#!/usr/bin/env bash
# Compile et lance le test de la liste des applications.
# Usage : bash tests/test_applis.sh [dossier du catalogue NanoKVM-Go-Apps]
set -eu
ICI="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
g++ -std=c++17 -O1 -Wall -Wextra -o "$T/test_applis" "$ICI/tests/test_applis.cpp" "$ICI/src/applis.cpp"
"$T/test_applis" "${1:-}"
