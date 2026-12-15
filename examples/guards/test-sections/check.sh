#!/bin/sh
# b-test-sections (docs/guards/go-catalog.md, build order 13): no comment
# in a Go test file names a test section. Enforces languages/go.md
# test-body-sections: no // Arrange, // Act, // Assert, // Given,
# // When or // Then.
#
# A line is flagged when a // comment holds only a section word, or a
# section word followed by a colon ("// Act", "// Given: a user"), or
# joins section words ("// Arrange & Act", "// When/Then"). Prose that
# starts with one of the words ("// When the cache misses, ...") is left
# alone.
#
# Usage: check.sh [dir...]   (default: .)
# Exit: 0 when clean, 1 when any line is flagged, 2 on usage error.

set -u

words='(arrange|act|assert|given|when|then)'
pattern="^[[:space:]]*//[[:space:]]*${words}([[:space:]]*([&/,+]|and)[[:space:]]*${words})*[[:space:]]*(:.*)?$"

[ "$#" -eq 0 ] && set -- .

for dir in "$@"; do
	if [ ! -d "$dir" ]; then
		echo "check.sh: not a directory: $dir" >&2
		exit 2
	fi
done

found=$(find "$@" -name '*_test.go' -type f -exec grep -nHEi "$pattern" {} + | sort)

if [ -n "$found" ]; then
	printf '%s\n' "$found" | sed 's/$/  <- b-test-sections: no section comments in tests (languages\/go.md test-body-sections)/'
	exit 1
fi
exit 0
