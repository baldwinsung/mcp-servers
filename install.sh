#!/bin/sh
# Install the MCP tools locally (no hosted service, no background process):
#   weather, cloudstatus, ixstatus (this repo) and onlinepresence
#   (github.com/baldwinsung/online-presence).
#
#   curl -fsSL https://raw.githubusercontent.com/baldwinsung/mcp-servers/main/install.sh | sh
#
# Downloads the latest release binaries for macOS or Linux, checks their
# SHA-256, puts them in ~/.local/bin (BINDIR=... to change) and, if Claude
# Code is installed, registers them. Re-run to update.
set -eu
BINDIR=${BINDIR:-$HOME/.local/bin}
GH=https://github.com/baldwinsung

case $(uname -s) in Darwin) os=darwin ;; Linux) os=linux ;; *) echo "unsupported system: $(uname -s)" >&2; exit 1 ;; esac
case $(uname -m) in x86_64 | amd64) arch=amd64 ;; arm64 | aarch64) arch=arm64 ;; *) echo "unsupported CPU: $(uname -m)" >&2; exit 1 ;; esac
if command -v sha256sum >/dev/null 2>&1; then sum() { sha256sum "$1"; }; else sum() { shasum -a 256 "$1"; }; fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$BINDIR"

# fetch <repo> <binary>...
fetch() {
	url=$GH/$1/releases/latest/download
	shift
	curl -fsSL -o "$tmp/SHA256SUMS" "$url/SHA256SUMS"
	for name; do
		f=${name}_${os}_${arch}
		curl -fsSL -o "$tmp/$f" "$url/$f"
		want=$(awk -v f="$f" '$2 == f {print $1}' "$tmp/SHA256SUMS")
		got=$(sum "$tmp/$f" | awk '{print $1}')
		[ -n "$want" ] && [ "$want" = "$got" ] || { echo "checksum mismatch: $f" >&2; exit 1; }
		chmod 0755 "$tmp/$f"
		mv "$tmp/$f" "$BINDIR/$name"
		echo "installed $BINDIR/$name"
	done
}
fetch mcp-servers mcp-weather mcp-cloudstatus mcp-ixstatus
fetch online-presence onlinepresence-server onlinepresence

# register <name> <binary> <argument>
register() {
	claude mcp remove --scope user "$1" >/dev/null 2>&1 || true
	claude mcp add --scope user "$1" -- "$BINDIR/$2" "$3" >/dev/null
	echo "Claude Code: added $1"
}
if command -v claude >/dev/null 2>&1; then
	register weather mcp-weather stdio
	register cloudstatus mcp-cloudstatus stdio
	register ixstatus mcp-ixstatus stdio
	register onlinepresence onlinepresence-server mcp
else
	echo "Claude Code not found. In another MCP client, add these commands:"
	echo "  $BINDIR/mcp-weather stdio"
	echo "  $BINDIR/mcp-cloudstatus stdio"
	echo "  $BINDIR/mcp-ixstatus stdio"
	echo "  $BINDIR/onlinepresence-server mcp"
fi
