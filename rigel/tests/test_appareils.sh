#!/usr/bin/env bash
# Compile et lance le test de la liste des appareils associés.
# Usage : bash tests/test_appareils.sh <dossier de lvgl>
set -eu
ICI="$(cd "$(dirname "$0")/.." && pwd)"
LV="${1:?dossier de lvgl}"
T="$(mktemp -d)"
g++ -std=c++20 -O1 -Wall -Wextra -Wno-deprecated-enum-enum-conversion -DLV_CONF_INCLUDE_SIMPLE -I"$LV" -I"$ICI/config" -o "$T/test_appareils" \
	"$ICI/tests/test_appareils.cpp" "$ICI/src/appareil/materiel.cpp"
"$T/test_appareils"
