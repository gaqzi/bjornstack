# Input checks shared by run.sh, rex-run.sh and freeze.sh. Sourced, not run.
#
# Needs $USAGE set by the sourcing script; the refusals print it and exit 2.
#   resolve_file <path>             a file's path through every symlink;
#                                   fails, printing nothing, when its
#                                   directory does not resolve
#   resolve <path>                  a symlink's target through every symlink:
#                                   the physical path of a directory, or of a
#                                   file; fails as resolve_file does
#   check_arm <value>               refuse an --arm value that is not a plain
#                                   name (letters, digits, '.', '_' and '-',
#                                   not starting with '-')
#   live_trusted <live dir>         succeed when the directory exists and
#                                   Claude Code trusts it (or a parent of it),
#                                   by ${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json;
#                                   tries the path as given, then its pwd -P
#   check_under <option> <file> <allowed>
#                                   print the file's resolved path, and
#                                   refuse (exit 2, nothing printed) a
#                                   --prompt or --stand-in file that does not
#                                   resolve, does not resolve under <allowed>,
#                                   a directory path ending in '/', or has
#                                   more than one hard link (its content
#                                   could change through the other name).
#                                   Call it as P="$(check_under ...)" || exit $?
#                                   and read exactly P: an exit inside $(...)
#                                   leaves only the subshell, and a second
#                                   resolve could see a swapped link.
#   check_seed <dir> <allowed>      print the directory's resolved path, and
#                                   refuse (exit 2, nothing printed) a --seed
#                                   that is not a directory resolving under
#                                   <allowed>, holds no beads.jsonl file, or
#                                   holds anywhere in it a symlink, a file with
#                                   more than one hard link, or an entry named
#                                   .git or .beads. Call it as check_under.
#   link_count <file>               the file's hard-link count

resolve_file() {
  local P="$1" D
  while [ -L "$P" ]; do
    D="$(cd -P "$(dirname "$P")" 2> /dev/null && pwd -P)" || return 1
    P="$(readlink "$P")"
    case "$P" in /*) ;; *) P="$D/$P" ;; esac
  done
  D="$(cd -P "$(dirname "$P")" 2> /dev/null && pwd -P)" || return 1
  echo "$D/$(basename "$P")"
}

resolve() {
  local P
  P="$(resolve_file "$1")" || return 1
  if [ -d "$P" ]; then
    (cd -P "$P" && pwd -P)
  else
    echo "$P"
  fi
}

check_arm() {
  case "$1" in
    "" | . | .. | -* | *[!A-Za-z0-9._-]*) echo "$USAGE" >&2; echo "refused: --arm '$1' is not a plain name" >&2; exit 2 ;;
  esac
}

live_trusted() {
  local dir trust_config="${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json"
  [ -d "$1" ] || return 1
  for dir in "$1" "$(cd "$1" && pwd -P)"; do
    while :; do
      jq -e --arg d "$dir" '.projects[$d].hasTrustDialogAccepted == true' "$trust_config" > /dev/null 2>&1 && return 0
      [ "$dir" != / ] && [ -n "$dir" ] || break
      dir="$(dirname "$dir")"
    done
  done
  return 1
}

link_count() {
  stat -c %h "$1"
}

check_under() {
  local RESOLVED LINKS
  RESOLVED="$(resolve_file "$2")" || { echo "$USAGE" >&2; echo "refused: $1 '$2' does not resolve (its directory is missing)" >&2; exit 2; }
  case "$RESOLVED" in
    "$3"*) ;;
    *) echo "$USAGE" >&2; echo "refused: $1 '$2' resolves to $RESOLVED, outside $3" >&2; exit 2 ;;
  esac
  if [ -f "$RESOLVED" ]; then
    LINKS="$(link_count "$RESOLVED")"
    [ "$LINKS" -le 1 ] || { echo "$USAGE" >&2; echo "refused: $1 '$2' has $LINKS hard links" >&2; exit 2; }
  fi
  echo "$RESOLVED"
}

refuse_seed() {
  echo "$USAGE" >&2
  echo "refused: --seed '$1' $2" >&2
  exit 2
}

check_seed() {
  local RESOLVED FOUND
  RESOLVED="$(resolve "$1")" && [ -d "$RESOLVED" ] || refuse_seed "$1" "is not a directory"
  case "$RESOLVED/" in
    "$2"*) ;;
    *) refuse_seed "$1" "resolves to $RESOLVED, outside $2" ;;
  esac
  [ -f "$RESOLVED/beads.jsonl" ] || refuse_seed "$1" "holds no beads.jsonl file"
  FOUND="$(find "$RESOLVED" \( -type l -o -type f -links +1 -o -iname .git -o -iname .beads \) -print)" \
    || refuse_seed "$1" "cannot be searched"
  [ -z "$FOUND" ] || refuse_seed "$1" "holds a symlink, a hard-linked file, .git or .beads: $FOUND"
  echo "$RESOLVED"
}
