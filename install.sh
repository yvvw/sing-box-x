#!/bin/sh
(
    set -eu
    fail() { printf '%s\n' "$*" >&2; exit 1; }
    platform=$(uname -s)-$(uname -m)
    case "$platform" in
        Linux-x86_64|Linux-amd64) arch=amd64 ;;
        Linux-aarch64|Linux-arm64) arch=arm64 ;;
        *) fail "Unsupported platform: $platform (Linux amd64/arm64 required)" ;;
    esac

    for tool in curl awk sha256sum tar mktemp; do
        command -v "$tool" >/dev/null || fail "Missing command: $tool"
    done
    releases=https://github.com/yvvw/sing-box-x/releases
    [ "$#" -le 1 ] || fail 'Usage: install.sh [directory]'
    bin=${1:-$HOME/.local/bin}
    case "$bin" in
        /*) ;;
        *) bin=$PWD/$bin ;;
    esac
    tmp=$(mktemp -d)
    stage=''
    trap 'rm -rf "$tmp"; if [ -n "$stage" ]; then rm -f "$stage"; fi' EXIT
    trap 'exit 1' HUP INT TERM
    fetch() { curl -fsSL --retry 3 --proto '=https' "$1" -o "$2"; }

    # Pin the archive to the version in the manifest even if Latest changes.
    fetch "$releases/latest/download/checksums.txt" "$tmp/checksums.txt"
    file=$(awk -v arch="$arch" '
        $2 ~ ("^sing-box-[0-9]+[.][0-9]+[.][0-9]+(-[A-Za-z0-9.-]+)?-linux-" arch "[.]tar[.]gz$") {
            print $2; count++
        }
        END { if (count != 1) exit 1 }
    ' "$tmp/checksums.txt") || fail "Expected one Linux $arch archive in checksums.txt"
    version=${file#sing-box-}
    version=${version%-linux-"$arch".tar.gz}
    fetch "$releases/download/v$version/$file" "$tmp/$file"
    awk -v file="$file" '$2 == file {print $1 "  " file}' "$tmp/checksums.txt" > "$tmp/selected"
    (cd "$tmp" && sha256sum -c selected) || fail 'SHA-256 verification failed'

    mkdir -p "$bin"
    stage=$(mktemp "$bin/.sing-box.XXXXXXXX")
    tar -xzOf "$tmp/$file" "${file%.tar.gz}/sing-box" > "$stage"
    [ -s "$stage" ] || fail 'Empty executable'
    chmod 755 "$stage"
    mv -fT "$stage" "$bin/sing-box"
    printf 'Installed sing-box %s at %s/sing-box\n' "$version" "$bin"
    case ":$PATH:" in
        *":$bin:"*) ;;
        *) printf 'Add %s to your PATH.\n' "$bin" ;;
    esac
)
