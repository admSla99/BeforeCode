#!/usr/bin/env bash
#
# Runs one shard of a package's top-level tests, so that CI can split a slow
# package over several jobs (plan bfc-0wnw).
#
#   scripts/test-shard.sh [--list] <index> <count> <package>
#
# Lists the top-level tests of <package> with `go test -list`, takes every
# <count>-th name starting at <index> (0-based, in the order go test lists
# them) and runs them with `go test -count=1 -timeout 30m -run '^(A|B|…)$'`.
# Subtests run with their parent. With --list it prints the selected names,
# one per line, instead of running them.
#
# It fails when `go test -list` fails or when the shard selects no test, so
# a shard can never pass by running nothing.

set -euo pipefail

list=false
if [ "${1:-}" = "--list" ]; then
	list=true
	shift
fi

if [ "$#" -ne 3 ]; then
	echo "usage: $0 [--list] <index> <count> <package>" >&2
	exit 2
fi
index=$1
count=$2
pkg=$3

case $index$count in
*[!0-9]*)
	echo "test-shard: index and count must be numbers: $index $count" >&2
	exit 2
	;;
esac
if [ "$count" -lt 1 ] || [ "$index" -ge "$count" ]; then
	echo "test-shard: need 0 <= index < count, got index $index, count $count" >&2
	exit 2
fi

# go test -list prints the names, then "ok <package> <time>"; on Windows a
# line may end in CR.
if ! out=$(go test -count=1 -list '^Test' "$pkg"); then
	printf '%s\n' "$out" >&2
	echo "test-shard: go test -list failed for $pkg" >&2
	exit 1
fi

selected=()
i=0
while IFS= read -r name; do
	name=${name%$'\r'}
	case $name in
	Test*) ;;
	*) continue ;;
	esac
	if [ $((i % count)) -eq "$index" ]; then
		selected+=("$name")
	fi
	i=$((i + 1))
done <<<"$out"

if [ "${#selected[@]}" -eq 0 ]; then
	echo "test-shard: shard $index of $count selects no test in $pkg ($i tests listed)" >&2
	exit 1
fi

if $list; then
	printf '%s\n' "${selected[@]}"
	exit 0
fi

pattern=$(
	IFS='|'
	echo "${selected[*]}"
)
echo "test-shard: shard $index of $count runs ${#selected[@]} of $i tests in $pkg"
exec go test -count=1 -timeout 30m -run "^($pattern)\$" "$pkg"
