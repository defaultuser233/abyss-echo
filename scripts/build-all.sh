#!/bin/bash
set -eu

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="${VERSION:-$(tr -d '\r' < VERSION)}"
DIST="${DIST:-dist}"
LDFLAGS="-s -w -X main.version=${VERSION}"
TARGETS="$ROOT/scripts/targets.txt"

mkdir -p "$DIST"
find "$DIST" -maxdepth 1 -type f -name 'abyss-echo_*' -exec rm -f {} +

build() {
	os="$1"
	arch="$2"
	arm="$3"
	ext=""
	if [ "$os" = "windows" ]; then
		ext=".exe"
	fi
	name="abyss-echo_${VERSION}_${os}_${arch}${ext}"
	printf '  %-16s %s/%s\n' "$name" "$os" "$arch"
	if [ -n "$arm" ]; then
		CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM="$arm" \
			go build -trimpath -ldflags "$LDFLAGS" -o "$DIST/$name" .
	else
		CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
			go build -trimpath -ldflags "$LDFLAGS" -o "$DIST/$name" .
	fi
}

echo "Building 深渊回响 ${VERSION}"
while read -r os arch arm; do
	os="${os%$'\r'}"
	arch="${arch%$'\r'}"
	arm="${arm%$'\r'}"
	if [ -z "$os" ]; then
		continue
	fi
	case "$os" in
	\#*) continue ;;
	esac
	build "$os" "$arch" "${arm:-}"
done < "$TARGETS"

(
	cd "$DIST"
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum abyss-echo_* > SHA256SUMS
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 abyss-echo_* > SHA256SUMS
	else
		echo "warning: sha256sum/shasum not found; SHA256SUMS was not written" >&2
	fi
)

echo
echo "Artifacts:"
ls -lh "$DIST" | sed '1d'
