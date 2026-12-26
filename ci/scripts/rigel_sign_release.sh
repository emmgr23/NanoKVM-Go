#!/usr/bin/env bash
# Signs the application bundle of a Rigel release.
#
#   RIGEL_SIGNING_KEY=<PEM> NANOKVM_UPDATE_VERIFIER=<path> rigel_sign_release.sh <version>
#
# Expects the CI build output in build/. Without a committed Rigel public key
# the unsigned bundle is kept. With one, signing is mandatory.
set -euo pipefail
export LC_ALL=C # same key order as build.py

version="${1:?usage: $0 <version>}"
cd "$(dirname "${BASH_SOURCE[0]}")/../.."

shopt -s nullglob
rigel_keys=(support/keys/rigel*.pub.pem)
if [[ "${#rigel_keys[@]}" -eq 0 ]]; then
    echo "::warning::no support/keys/rigel*.pub.pem: publishing an UNSIGNED bundle (see support/keys/README.md)"
    exit 0
fi
if [[ -z "${RIGEL_SIGNING_KEY:-}" ]]; then
    echo "support/keys has a Rigel public key but RIGEL_SIGNING_KEY is empty" >&2
    exit 1
fi
verifier="${NANOKVM_UPDATE_VERIFIER:?}"

work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT

rigel_args=()
for key in "${rigel_keys[@]}"; do
    rigel_args+=(--public-key "$key")
done

# The built ring must be exactly the checked-in keys, so a tampered build
# cannot get an extra key signed into every device.
python3 support/scripts/update_signing.py keyring \
    --public-key support/keys/nanokvm-go-release.pub.pem \
    --public-key support/keys/nanokvm-go-ci.pub.pem \
    "${rigel_args[@]}" \
    --output "$work/expected-keys.json"
cmp "$work/expected-keys.json" build/update-keys.json

(umask 077 && printf '%s\n' "$RIGEL_SIGNING_KEY" >"$work/signing.pem")
unset RIGEL_SIGNING_KEY
# package_update checks that the packaged kvmcomm ring pins this key.
python3 build.py package_update --version "$version" --signing-key "$work/signing.pem"

# What a device with default settings does: accept Rigel's keys only.
python3 support/scripts/update_signing.py keyring "${rigel_args[@]}" --output "$work/rigel-keys.json"
mkdir "$work/bundle"
tar -xzf "build/update/nanokvm-go_${version}.tar.gz" -C "$work/bundle"
"$verifier" bundle \
    --bundle "$work/bundle/nanokvm-go_${version}" \
    --keyring "$work/rigel-keys.json" \
    --requested-version "$version"
