#!/bin/sh
# Builds the files of a release in dist/release. It publishes nothing.
# Usage: ./scripts/package.sh v0.1.0-alpha.1
set -eu

cd -- "$(dirname -- "$0")/.."

fail() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

version=${1:-}
printf '%s' "$version" | grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?' ||
  fail 'the version must look like v0.1.0 or v0.1.0-alpha.1'

out=dist/release
name=inktocloud-$version-remarkable
rm -rf "$out"
mkdir -p "$out/$name/receiver"

# What changed comes from the section of this version in CHANGELOG.md.
changes=$(awk -v version="${version#v}" '
  /^## / { found = ($2 == version); next }
  found
' CHANGELOG.md)
[ -n "$changes" ] || fail "CHANGELOG.md has no section for ${version#v}"

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath \
  -ldflags="-s -w -X main.version=$version" -o "$out/$name/inktocloud" ./cmd/inktocloud
cp scripts/install.sh scripts/uninstall.sh scripts/tablet.sh LICENSE "$out/$name"
cp "$(go env GOROOT)/LICENSE" "$out/$name/LICENSE-Go"
cp receiver/src/* "$out/$name/receiver"

checksum() {
  if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}
(cd "$out/$name" && checksum inktocloud >SHA256SUMS)
(cd "$out" && zip -qrX "$name.zip" "$name" && checksum "$name.zip" >"$name.zip.sha256")

cat >"$out/notes.md" <<TEXT
> [!WARNING]
> **For testing, at your own risk and without warranty.** Do not use it as your only backup.
> Tested only on one **reMarkable Paper Pro with system version 3.29.1.0**. On another Paper Pro version, a Paper Pro Move or a Paper Pure, the installer warns you and automatic backups stay off. It does not work on the reMarkable 1 or 2.

**To install it,** follow [Before you start](https://github.com/Jocobii/InkToCloud/blob/$version/docs/setup/1-before-you-start.md). You need \`$name.zip\`.

**To update,** unzip it, connect the tablet and run \`sh install.sh\`. If the changes mention the receiver, also replace its files in Apps Script and deploy a new version.
$changes
TEXT

printf 'Ready in %s:\n' "$out"
ls "$out"
