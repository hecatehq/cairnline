#!/usr/bin/env bash
set -euo pipefail

version="${1:-}"
if [[ -z "${version}" ]]; then
  echo "usage: $0 <version>" >&2
  exit 2
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
make views
go test ./internal/app -run '^TestProjectStatusView_BundleBuiltAndFresh$'
# Stage this run separately. A failed verification leaves earlier archives intact.
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
dist="$stage/dist"
tmp="$stage/tmp"
mkdir -p "$dist" "$tmp"

targets=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
)

for target in "${targets[@]}"; do
  goos="${target%/*}"
  goarch="${target#*/}"
  name="cairnline_${version}_${goos}_${goarch}"
  work="${tmp}/${name}"
  binary="cairnline"
  if [[ "${goos}" == "windows" ]]; then
    binary="cairnline.exe"
  fi
  mkdir -p "${work}"

  CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${version}" \
    -o "${work}/${binary}" \
    "${root}/cmd/cairnline"

  cp "${root}/README.md" "${root}/LICENSE" "${work}/"
  tar -C "${work}" -czf "${dist}/${name}.tar.gz" "${binary}" README.md LICENSE
done

# Inspect the extracted native archive before publishing any checksum.
host="$(go env GOHOSTOS)_$(go env GOHOSTARCH)"
native="cairnline"
if [[ "$host" == windows_* ]]; then native="cairnline.exe"; fi
mkdir -p "$tmp/verify"
tar -C "$tmp/verify" -xzf "$dist/cairnline_${version}_$host.tar.gz"
bun internal/app/views/verify/stdio.ts "$tmp/verify/$native"
(cd "$dist" && shasum -a 256 cairnline_*.tar.gz > checksums.txt)
mkdir -p "$root/dist"
mv "$dist"/*.tar.gz "$dist/checksums.txt" "$root/dist/"
