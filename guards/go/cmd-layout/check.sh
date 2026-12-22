#!/bin/sh
# b-cmd-layout and b-grab-bag-pkg (guards/go/catalog.md, build
# order 23): one go list pass over a layout root.
#
# - b-cmd-layout: every package main lives in cmd/<name>/ directly under
#   the root (languages/go.md layout-cmd). A package main at the root is
#   allowed when <root>/.bjornstack/conventions.md mentions layout-cmd,
#   the local exception that rule names. No directory named pkg exists
#   under the root (languages/go.md pkg-internal).
# - b-grab-bag-pkg: no package is named for a technical role
#   (languages/go.md proto-packages; tenets/structure-is-intent.md
#   no-grab-bag-packages).
#
# Usage: check.sh [root]   (default: .; the module root in a real repo)
# Run from inside the module so go list resolves the packages.
# Exit: 0 when clean, 1 when anything is flagged, 2 when go list fails.

set -u

root=${1:-.}
root=$(cd "$root" && pwd) || exit 2

grab_bag='utils util helpers helper common misc shared models types base lib'

status=0
flag() {
	echo "$1"
	status=1
}

root_exception=no
if [ -f "$root/.bjornstack/conventions.md" ] &&
	grep -q 'layout-cmd' "$root/.bjornstack/conventions.md"; then
	root_exception=yes
fi

listing=$(cd "$root" && go list -f '{{.Name}} {{.Dir}}' ./...) || exit 2

while read -r name dir; do
	[ -n "$name" ] || continue
	rel=${dir#"$root"}
	rel=${rel#/}
	[ -n "$rel" ] || rel=.

	if [ "$name" = main ]; then
		case "$rel" in
		.)
			[ "$root_exception" = yes ] ||
				flag "$rel: package main at the root, and .bjornstack/conventions.md records no layout-cmd exception (b-cmd-layout, languages/go.md layout-cmd)"
			;;
		cmd/*/*) flag "$rel: package main nested below cmd/<name>/ (b-cmd-layout, languages/go.md layout-cmd)" ;;
		cmd/*) ;;
		*) flag "$rel: package main outside cmd/<name>/ (b-cmd-layout, languages/go.md layout-cmd)" ;;
		esac
	fi

	for bad in $grab_bag; do
		if [ "$name" = "$bad" ]; then
			flag "$rel: package $name is named for a technical role; name it for the domain it owns (b-grab-bag-pkg, languages/go.md proto-packages)"
		fi
	done
done <<LIST
$listing
LIST

pkgdirs=$(cd "$root" && find . -type d -name pkg -not -path './vendor/*' -not -path '*/.git/*' | sed 's|^\./||' | sort)
while IFS= read -r d; do
	[ -n "$d" ] || continue
	flag "$d: a pkg/ directory; supporting packages go under internal/ (b-cmd-layout, languages/go.md pkg-internal)"
done <<LIST
$pkgdirs
LIST

exit "$status"
