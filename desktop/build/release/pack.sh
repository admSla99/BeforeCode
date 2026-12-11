#!/bin/sh
# pack.sh writes the Desktop download of a release: the built app with the
# bfc of the same tag beside it, plus LICENSE and README.md (ADR 0027).
#
#   pack.sh <tag> <goos> <app> <dist> [<out>]
#
# <tag>   the release tag, such as v0.6.0
# <goos>  windows, darwin or linux (the Desktop downloads are windows_amd64,
#         darwin_arm64 and linux_amd64)
# <app>   the built app: bfc-desktop.exe, bfc-desktop.app or bfc-desktop
# <dist>  GoReleaser's dist/ folder with bfc_<version>_<goos>_<arch> archives
# <out>   where to write the Desktop archive; <dist> when left out
#
# It runs the bundled bfc version and fails unless it prints "bfc <tag>".
# It prints the path of the archive it wrote.
set -eu

die() {
	echo "pack.sh: $*" >&2
	exit 1
}

[ $# -ge 4 ] || die "usage: pack.sh <tag> <goos> <app> <dist> [<out>]"
tag=$1
goos=$2
app=$3
dist=$4
out=${5:-$dist}
version=${tag#v}

case $goos in
windows) arch=amd64 bfc=bfc.exe appname=bfc-desktop.exe ext=zip bfcext=zip ;;
darwin) arch=arm64 bfc=bfc appname=bfc-desktop.app ext=zip bfcext=tar.gz ;;
linux) arch=amd64 bfc=bfc appname=bfc-desktop ext=tar.gz bfcext=tar.gz ;;
*) die "no Desktop download for $goos; the platforms are windows_amd64, darwin_arm64 and linux_amd64" ;;
esac

bfcarchive=$dist/bfc_${version}_${goos}_${arch}.$bfcext
[ -f "$bfcarchive" ] || die "$bfcarchive not found"
[ -e "$app" ] || die "$app not found"
mkdir -p "$out"
out=$(cd "$out" && pwd)
name=bfc-desktop_${version}_${goos}_${arch}.$ext

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bfc" "$tmp/stage"

# bsdtar reads and writes zip files; it is tar on macOS and
# System32\tar.exe on Windows.
ziptar() {
	if command -v bsdtar >/dev/null 2>&1; then
		command bsdtar "$@"
	elif tar --version 2>/dev/null | grep -q bsdtar; then
		tar "$@"
	elif [ -n "${SYSTEMROOT:-}" ] && command -v cygpath >/dev/null 2>&1; then
		"$(cygpath -u "$SYSTEMROOT")/System32/tar.exe" "$@"
	else
		die "no zip, unzip or bsdtar to handle zip files"
	fi
}

case $bfcext in
zip)
	if command -v unzip >/dev/null 2>&1; then
		unzip -q "$bfcarchive" -d "$tmp/bfc"
	else
		ziptar -xf "$bfcarchive" -C "$tmp/bfc"
	fi
	;;
# Through stdin and stdout, so GNU tar does not read C:\... as a host name.
*) (cd "$tmp/bfc" && tar -xzf -) <"$bfcarchive" ;;
esac
for f in "$bfc" LICENSE README.md; do
	[ -f "$tmp/bfc/$f" ] || die "$bfcarchive has no $f"
	cp "$tmp/bfc/$f" "$tmp/stage/$f"
done
chmod +x "$tmp/stage/$bfc"
cp -R "$app" "$tmp/stage/$appname"

got=$("$tmp/stage/$bfc" version) || die "the bundled $bfc version failed"
[ "$got" = "bfc $tag" ] || die "the bundled $bfc version printed \"$got\", want \"bfc $tag\""

rm -f "$out/$name"
case $ext in
tar.gz) (cd "$tmp/stage" && tar -czf - "$appname" "$bfc" LICENSE README.md) >"$out/$name" || {
	rm -f "$out/$name"
	die "could not write $out/$name"
} ;;
zip)
	if command -v ditto >/dev/null 2>&1; then
		# ditto keeps the .app bundle's symlinks and attributes.
		ditto -c -k "$tmp/stage" "$out/$name"
	elif command -v zip >/dev/null 2>&1; then
		(cd "$tmp/stage" && zip -qry "$out/$name" "$appname" "$bfc" LICENSE README.md)
	else
		ziptar -a -cf "$out/$name" -C "$tmp/stage" "$appname" "$bfc" LICENSE README.md
	fi
	;;
esac
echo "$out/$name"
