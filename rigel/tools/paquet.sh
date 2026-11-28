#!/usr/bin/env bash
# Fabrique le paquet du boîtier : dist/rigel-<version>-armhf.tar.gz
# (rigel_ui, rigel_garde, essai.sh, installer.sh, desinstaller.sh, basculer.sh, LISEZMOI.txt, SHA256SUMS).
# Usage : bash tools/paquet.sh <chemin vers lvgl>
set -eu
ICI="$(cd "$(dirname "$0")/.." && pwd)"
LVGL="${1:?chemin vers lvgl}"
VERSION=$(sed -n 's/.*VERSION_RIGEL = "\(.*\)";/\1/p' "$ICI/src/pages.hpp")
cmake -S "$ICI" -B "$ICI/build-arm" -DCMAKE_TOOLCHAIN_FILE="$ICI/cmake/armhf.cmake" \
	-DRIGEL_APPAREIL=ON -DLVGL_DIR="$LVGL" -DCMAKE_BUILD_TYPE=Release >/dev/null
cmake --build "$ICI/build-arm" -j"$(nproc)" >/dev/null 2>&1 || { echo "échec de compilation : cmake --build build-arm"; exit 1; }
NOM="rigel-$VERSION-armhf"
D="$ICI/dist/$NOM"
rm -rf "$D" && mkdir -p "$D"
arm-linux-gnueabihf-strip -o "$D/rigel_ui" "$ICI/build-arm/rigel_ui"
arm-linux-gnueabihf-strip -o "$D/rigel_garde" "$ICI/build-arm/rigel_garde"
cp "$ICI/boitier/essai.sh" "$ICI/boitier/installer.sh" "$ICI/boitier/desinstaller.sh" "$ICI/boitier/basculer.sh" "$ICI/boitier/LISEZMOI.txt" "$D/"
chmod 755 "$D"/*.sh "$D/rigel_ui" "$D/rigel_garde"
( cd "$D" && sha256sum rigel_ui rigel_garde > SHA256SUMS )
tar -C "$ICI/dist" -czf "$ICI/dist/$NOM.tar.gz" "$NOM"
( cd "$ICI/dist" && sha256sum "$NOM.tar.gz" > "$NOM.tar.gz.sha256" )
echo "$ICI/dist/$NOM.tar.gz"
cat "$ICI/dist/$NOM.tar.gz.sha256"
