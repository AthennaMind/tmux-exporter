#!/usr/bin/env bash
# Build one tmux release from source and install it under a prefix.
# The integration tests use it to run against several tmux versions.
#
# Usage: scripts/build-tmux.sh VERSION PREFIX [SHA256]
#
#   scripts/build-tmux.sh 3.8 "$HOME/.cache/tmux/3.8"
#   TMUX_BINARY="$HOME/.cache/tmux/3.8/bin/tmux" make test-integration
#
# With SHA256 the tarball is checked before the build.
#
# Needs a C compiler, make, pkg-config, bison and the libevent and ncurses
# headers. On Debian and Ubuntu:
#
#   apt-get install build-essential pkg-config bison libevent-dev libncurses-dev
set -euo pipefail

usage="usage: $0 VERSION PREFIX [SHA256]"
version="${1:?$usage}"
prefix="${2:?$usage}"
sha256="${3:-}"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

url="https://github.com/tmux/tmux/releases/download/${version}/tmux-${version}.tar.gz"
echo "downloading ${url}"
curl -fsSL --retry 3 -o "${work}/tmux.tar.gz" "${url}"

if [[ -n "${sha256}" ]]; then
  echo "${sha256}  ${work}/tmux.tar.gz" | sha256sum -c -
fi

tar -xzf "${work}/tmux.tar.gz" -C "${work}"
cd "${work}/tmux-${version}"

./configure --prefix="${prefix}" >/dev/null
make -j"$(nproc)" >/dev/null
make install >/dev/null

"${prefix}/bin/tmux" -V
