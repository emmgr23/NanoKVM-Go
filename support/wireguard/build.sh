#!/usr/bin/env bash
# Builds wireguard.ko and layout_check.ko for the NanoKVM Go+ kernel (4.19.125).
# Runs in the image from Dockerfile, see README.md. Usage: build.sh [output folder]
set -euo pipefail

readonly KERNEL_URL="https://github.com/sipeed/maix_ax620e_sdk_kernel"
readonly KERNEL_COMMIT="f0c18b62e4c4aca3638ca55bc0f359f9e724254f"
readonly WIREGUARD_URL="https://git.zx2c4.com/wireguard-linux-compat"
readonly WIREGUARD_TAG="v1.0.20220627"
readonly WIREGUARD_COMMIT="18fbcd68a35a892527345dc5679d0b2d860ee004"

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
output="$(mkdir -p "${1:-$here/build}" && cd "${1:-$here/build}" && pwd)"
kernel_config="$here/../../docs/orion/orion_kernel.config"
# Fixed path: it ends up in the module, so another one would change the file.
work=/tmp/nanokvm-wireguard
rm -rf -- "$work"
mkdir "$work"

export ARCH=arm KBUILD_BUILD_USER=nanokvm KBUILD_BUILD_HOST=build KBUILD_BUILD_TIMESTAMP="2022-06-27"

echo "Fetching the sources..."
git init -q "$work/sdk"
git -C "$work/sdk" sparse-checkout set linux/linux-4.19.125
git -C "$work/sdk" fetch -q --depth 1 --filter=blob:none "$KERNEL_URL" "$KERNEL_COMMIT"
git -C "$work/sdk" remote add origin "$KERNEL_URL"
git -C "$work/sdk" config remote.origin.promisor true
git -C "$work/sdk" config remote.origin.partialclonefilter blob:none
git -C "$work/sdk" -c advice.detachedHead=false checkout -q "$KERNEL_COMMIT"
git -c advice.detachedHead=false clone -q --depth 1 --branch "$WIREGUARD_TAG" "$WIREGUARD_URL" "$work/wireguard"
test "$(git -C "$work/wireguard" rev-parse HEAD)" = "$WIREGUARD_COMMIT"

kernel="$work/sdk/linux/linux-4.19.125"
kbuild=(make -s -C "$kernel" -j"$(nproc)" CROSS_COMPILE=arm-linux-gnueabihf-
    CC="arm-linux-gnueabihf-gcc-10 -mfloat-abi=soft" HOSTCC=gcc-10 "HOSTCFLAGS=-fcommon -O2 -w")

echo "Preparing the kernel tree..."
cp "$kernel_config" "$kernel/.config"
"${kbuild[@]}" olddefconfig
"${kbuild[@]}" modules_prepare

# The kernel has no NET_UDP_TUNNEL: link its own two source files into the module.
module="$work/wireguard/src"
cp "$kernel/net/ipv4/udp_tunnel.c" "$module/udp_tunnel4.c"
cp "$kernel/net/ipv6/ip6_udp_tunnel.c" "$module/udp_tunnel6.c"
sed -i '/^MODULE_/d;/^EXPORT_SYMBOL/d' "$module/udp_tunnel4.c" "$module/udp_tunnel6.c"
sed -i 's/^wireguard-y := main.o/wireguard-y := udp_tunnel4.o udp_tunnel6.o main.o/' "$module/Kbuild"
grep -q 'udp_tunnel4.o' "$module/Kbuild"

mkdir "$work/layout_check"
cp "$here/layout_check.c" "$work/layout_check/"
echo 'obj-m := layout_check.o' >"$work/layout_check/Kbuild"

# Without a full kernel build there is no Module.symvers, so modpost reports
# every kernel symbol as undefined. insmod checks them on the device.
for name in wireguard layout_check; do
    echo "Building $name.ko..."
    source_dir="$module"
    [ "$name" = wireguard ] || source_dir="$work/$name"
    "${kbuild[@]}" M="$source_dir" modules 2>&1 |
        { grep -vE 'undefined!$|Module.symvers|is missing; modules will|^$' || true; }
    arm-linux-gnueabihf-strip --strip-debug -o "$output/$name.ko" "$source_dir/$name.ko"
done

modinfo -F vermagic "$output/wireguard.ko"
(cd "$output" && sha256sum wireguard.ko layout_check.ko)
