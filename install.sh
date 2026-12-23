#!/bin/sh
# Install bfc (BeforeCode) on Linux or macOS from a GitHub release:
#
#   curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
#
# It downloads the release archive for this OS and architecture, checks it
# against the release's checksums.txt and puts bfc into ~/.local/bin. It
# needs no sudo, edits no shell profile and never calls the GitHub API.
# The Desktop app installs and updates itself: with the Desktop option the
# script installs bfc as without it and names the page to download the app from.
#
# Options, as environment variables (or flags when run as a file):
#   BFC_VERSION      release tag to install, e.g. v0.1.5 (--version); default: latest
#   BFC_INSTALL_DIR  directory for bfc (--dir); default: $HOME/.local/bin
#   BFC_DESKTOP=1    also name the download page of the Desktop app (--desktop)
#   BFC_BASE_URL     repository URL; default: https://github.com/admSla99/BeforeCode
set -eu

base_url=${BFC_BASE_URL:-https://github.com/admSla99/BeforeCode}
base_url=${base_url%/}
releases=$base_url/releases
version=${BFC_VERSION:-}
install_dir=${BFC_INSTALL_DIR:-}
desktop=${BFC_DESKTOP:-}

say() {
	printf '%s\n' "$*"
}

die() {
	printf 'install.sh: %s\n' "$*" >&2
	exit 1
}

usage() {
	say "usage: install.sh [--version <tag>] [--dir <directory>] [--desktop]"
	say "Installs bfc from $releases."
}

while [ $# -gt 0 ]; do
	case $1 in
	--version)
		[ $# -ge 2 ] || die "--version needs a tag, such as v0.1.5"
		version=$2
		shift 2
		;;
	--version=*)
		version=${1#*=}
		shift
		;;
	--dir)
		[ $# -ge 2 ] || die "--dir needs a directory"
		install_dir=$2
		shift 2
		;;
	--dir=*)
		install_dir=${1#*=}
		shift
		;;
	--desktop)
		desktop=1
		shift
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		usage >&2
		die "unknown option: $1"
		;;
	esac
done

# 1. The OS and architecture, named as in the release archives.
system=$(uname -s)
machine=$(uname -m)
case $system in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "no bfc for the OS $system ($machine) here; on Windows use install.ps1, or download bfc from $releases" ;;
esac
case $machine in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "no bfc for $os on the architecture $machine; see $releases" ;;
esac

if [ -z "$install_dir" ]; then
	[ -n "${HOME:-}" ] || die "HOME is not set; set BFC_INSTALL_DIR or pass --dir"
	install_dir=$HOME/.local/bin
fi

# The tools: curl or wget, tar, and sha256sum or shasum.
if command -v curl >/dev/null 2>&1; then
	downloader=curl
elif command -v wget >/dev/null 2>&1; then
	downloader=wget
else
	die "neither curl nor wget is installed; install one of them and run this again"
fi
command -v tar >/dev/null 2>&1 || die "tar is not installed; install it and run this again"
if command -v sha256sum >/dev/null 2>&1; then
	hasher=sha256sum
elif command -v shasum >/dev/null 2>&1; then
	hasher=shasum
else
	die "neither sha256sum nor shasum is installed, so the download cannot be checked"
fi

# sha256 <file> prints the file's SHA-256 in hex.
sha256() {
	if [ "$hasher" = sha256sum ]; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi | awk '{ print $1 }'
}

# download <url> <file>
download() {
	if [ "$downloader" = curl ]; then
		curl -fsSL -o "$2" "$1"
	else
		wget -q -O "$2" "$1"
	fi
}

# latest_location prints the Location of <releases>/latest without following it.
latest_location() {
	if [ "$downloader" = curl ]; then
		curl -fsS -o /dev/null -w '%{redirect_url}' "$releases/latest"
	else
		wget --max-redirect=0 -S -O /dev/null "$releases/latest" 2>&1 |
			sed -n 's/^ *[Ll]ocation: *//p' | tr -d '\r' | tail -n 1
	fi
}

# 2. The tag: BFC_VERSION, or the latest release from the redirect.
if [ -n "$version" ]; then
	case $version in
	v*) tag=$version ;;
	*) tag=v$version ;;
	esac
else
	location=$(latest_location) || die "could not look up the latest release at $releases/latest"
	case $location in
	*/releases/tag/?*) tag=${location##*/releases/tag/} ;;
	*) die "could not find the latest release: $releases/latest does not redirect to a release" ;;
	esac
	case $tag in
	v[0-9]*) ;;
	*) die "the latest release has the tag $tag, which is not a version" ;;
	esac
	case $tag in
	*-*) die "the latest release points to the pre-release $tag; install it with BFC_VERSION=$tag" ;;
	esac
fi

archive=bfc_${tag#v}_${os}_${arch}.tar.gz
download_url=$releases/download/$tag

# 3. Download into a new temporary directory, removed on exit.
tmp=$(mktemp -d 2>/dev/null || mktemp -d -t bfc)
trap 'rm -rf "$tmp"' EXIT
trap 'rm -rf "$tmp"; exit 1' HUP INT TERM

say "Installing bfc $tag for $os/$arch from $releases"
download "$download_url/checksums.txt" "$tmp/checksums.txt" ||
	die "could not download checksums.txt of $tag; is $tag a release? See $releases"
download "$download_url/$archive" "$tmp/$archive" ||
	die "release $tag has no archive $archive for $os/$arch; see $releases/tag/$tag"

# 4. Check the archive against checksums.txt before installing anything.
expected=$(awk -v name="$archive" '$2 == name { print $1; exit }' "$tmp/checksums.txt")
[ -n "$expected" ] || die "checksums.txt of $tag has no line for $archive; nothing was installed"
actual=$(cd "$tmp" && sha256 "$archive")
[ "$actual" = "$expected" ] ||
	die "checksum mismatch for $archive: checksums.txt says $expected, the download has $actual; nothing was installed"

# 5. Extract only the binary and move it into place.
(cd "$tmp" && tar -xzf "$archive" bfc) || die "could not extract bfc from $archive"
mkdir -p "$install_dir" || die "could not create $install_dir"
cp "$tmp/bfc" "$install_dir/.bfc.new.$$" || die "could not write into $install_dir"
chmod 755 "$install_dir/.bfc.new.$$"
mv -f "$install_dir/.bfc.new.$$" "$install_dir/bfc" || {
	rm -f "$install_dir/.bfc.new.$$"
	die "could not replace $install_dir/bfc"
}

# 6. Report the installed version.
say "Installed $install_dir/bfc"
"$install_dir/bfc" version || true

# 7. Where the Desktop app is.
if [ "$desktop" = 1 ]; then
	say ""
	say "This script does not install the Desktop app. Download it for Windows x64 and Linux x64 from $releases/tag/$tag"
fi

# 8. How to put bfc on PATH.
case ":$PATH:" in
*":$install_dir:"*) ;;
*)
	say ""
	say "$install_dir is not on your PATH. Add it in your shell profile (~/.profile, ~/.bashrc or ~/.zshrc):"
	say "  export PATH=\"$install_dir:\$PATH\""
	;;
esac
