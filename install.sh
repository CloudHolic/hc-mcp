#!/bin/sh
# Installs hc-mcp to ~/.config/hc-mcp/hc-mcp.
# Set HC_MCP_VERSION to a tag such as v0.1.0 to install that release instead of the latest one.
set -eu

repo="CloudHolic/hc-mcp"
dir="$HOME/.config/hc-mcp"

fail() {
	echo "hc-mcp install: $*" >&2
	exit 1
}

fetch() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL -o "$2" "$1" || fail "cannot download $1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1" || fail "cannot download $1"
	else
		fail "needs curl or wget"
	fi
}

# Prints where the latest-release page redirects, which ends in the tag. Unlike the GitHub API, the
# page has no hourly limit.
latest() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -S --spider "https://github.com/$repo/releases/latest" 2>&1 | sed -n 's/^ *[Ll]ocation: *//p' | tail -n 1 | tr -d '\r'
	else
		echo "needs curl or wget" >&2
		return 1
	fi
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		fail "needs sha256sum or shasum"
	fi
}

case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*) fail "unsupported system $(uname -s); on Windows, use install.ps1" ;;
esac

case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "unsupported architecture $(uname -m)" ;;
esac

if [ -n "${HC_MCP_VERSION:-}" ]; then
	tag="$HC_MCP_VERSION"
	case "$tag" in
		v*) ;;
		*) fail "HC_MCP_VERSION must be a release tag such as v0.1.0" ;;
	esac
else
	url=$(latest) || fail "cannot find the latest release"
	tag="${url##*/}"
	case "$tag" in
		v*) ;;
		*) fail "cannot find the latest release (got $url)" ;;
	esac
fi

version="${tag#v}"
asset="hc-mcp_${version}_${os}_${arch}"
base="https://github.com/$repo/releases/download/$tag"

mkdir -p "$dir"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading hc-mcp $tag for $os/$arch"
fetch "$base/$asset" "$tmp/$asset"
fetch "$base/hc-mcp_${version}_checksums.txt" "$tmp/checksums.txt"

want=$(awk -v a="$asset" '$2 == a { print $1 }' "$tmp/checksums.txt")
[ -n "$want" ] || fail "the checksums of $tag do not list $asset"
[ "$(sha256 "$tmp/$asset")" = "$want" ] || fail "$asset does not match its checksum; nothing was installed"

chmod 755 "$tmp/$asset"
# The temporary folder may be on another file system; the final rename within $dir replaces the
# file in one step, even while hc-mcp is running.
mv "$tmp/$asset" "$dir/hc-mcp.new"
mv "$dir/hc-mcp.new" "$dir/hc-mcp"

echo "Installed $dir/hc-mcp"
echo "Register this path with your MCP client. Later releases: \"$dir/hc-mcp\" update"
