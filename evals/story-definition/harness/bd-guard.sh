#!/usr/bin/env bash
# The bd of a seeded eval session: pass an allowed command on to the real bd,
# on the run folder's database only, and refuse everything else with exit 2.
# The session is unattended and may run any bd command without asking, so
# nothing it passes may reach outside the run folder: no flag that names a
# file, directory, database or repo is allowed.
#
# Usage: bd-guard.sh <real bd> <run folder> [bd arguments...]
set -euo pipefail

REAL_BD="$1"
RUN_FOLDER="$2"
shift 2

refuse() {
  echo "bd guard: $*" >&2
  exit 2
}

GLOBAL_SWITCHES="--json --quiet -q --readonly --help -h"

# allow_flags <command>: set SWITCHES (flags without a value) and VALUE_FLAGS to
# what the command takes, or refuse a command that is not allowed. Before adding
# a flag, check with bd <command> --help that it reads and writes no file.
allow_flags() {
  local switches="" values=""
  case "$1" in
    show) switches="--short --long" ;;
    list)
      switches="--all --flat --long --ready --no-parent --no-pager"
      values="--parent --status -s --type -t --limit -n --label -l --label-any --priority -p" ;;
    ready) values="--parent --type -t --limit -n --label -l --priority -p" ;;
    search) values="--query --status -s --type -t --limit -n --label -l --desc-contains" ;;
    create)
      switches="--silent --no-inherit-labels"
      values="--title --type -t --parent --description -d --acceptance --design --notes --labels -l --priority -p --deps" ;;
    update)
      switches="--claim --force"
      values="--title --type -t --parent --description -d --acceptance --design --notes --append-notes --status -s --priority -p --add-label --remove-label" ;;
    close)
      switches="--force -f"
      values="--reason -r" ;;
    comments) switches="--local-time" ;;
    "dep add") values="--type -t --blocked-by --depends-on" ;;
    "dep list") values="--direction --type -t" ;;
    "dep tree") values="--direction --status --max-depth -d" ;;
    remember) values="--key" ;;
    # "dep" and "label" alone wait for their subcommand.
    dep | "dep remove" | label | "label add" | "label remove" | "label list" | "label list-all") ;;
    memories | prime | help | version) ;;
    *) refuse "bd $1 is not allowed here; read with bd show or bd list, write with bd create, update, close, comments, dep or label" ;;
  esac
  SWITCHES="$GLOBAL_SWITCHES $switches"
  VALUE_FLAGS="$values"
}

# refuse_flag <command> <flag>: say what to do instead where there is a way.
refuse_flag() {
  local hint=""
  case "$2" in
    --body-file | --stdin) hint="; pass the text with --description" ;;
    --design-file) hint="; pass the text with --design" ;;
    --reason-file) hint="; pass the text with --reason" ;;
    -f | --file) hint="; pass the text as an argument, one bead or comment per command" ;;
    -C | --directory | --db | --database | --global | --repo) hint="; bd always uses this folder's database, so drop the flag" ;;
  esac
  refuse "flag $2 is not allowed on bd ${1:-without a command}$hint"
}

# check_arguments <bd arguments...>: refuse a command or flag that is not
# allowed. It reads flags as bd does: a value flag takes the next argument, even
# one that starts with "-", and "--" ends the flags. Attached values (-Cdir) and
# clusters (-qC) match no flag name, so they are refused, as is a value on a
# switch (--help=false). bd takes the word after --help or -h as its value while
# it looks for the command, so no command word may follow them.
check_arguments() {
  local command="" arg name takes_value=0 flags_ended=0 help_flag=""
  SWITCHES="$GLOBAL_SWITCHES"
  VALUE_FLAGS=""
  for arg in "$@"; do
    if [ "$takes_value" = 1 ]; then
      takes_value=0
      continue
    fi
    if [ "$flags_ended" = 0 ]; then
      case "$arg" in
        --)
          flags_ended=1
          continue ;;
        -?*)
          name="${arg%%=*}"
          case "$name" in *" "*) refuse_flag "$command" "$name" ;; esac
          case " $SWITCHES " in
            *" $name "*)
              [ "$name" = "$arg" ] || refuse "flag $arg is not allowed: $name takes no value here, so drop the =value"
              case "$name:$command" in
                --help: | -h: | --help:dep | -h:dep | --help:label | -h:label | --help:comments | -h:comments)
                  help_flag="$name" ;;
              esac
              continue ;;
          esac
          case " $VALUE_FLAGS " in
            *" $name "*)
              [ "$name" != "$arg" ] || takes_value=1
              continue ;;
          esac
          refuse_flag "$command" "$name" ;;
      esac
    fi
    [ -z "$help_flag" ] ||
      refuse "$help_flag is not allowed before $arg; put it after the command words, as in bd dep add $help_flag"
    case "$command" in
      "") command="$arg" ;;
      dep | label) command="$command $arg" ;;
      *) continue ;;
    esac
    allow_flags "$command"
  done
}

check_arguments "$@"

# bd runs the scripts in hooks/ and follows redirect to another database.
for entry in hooks redirect; do
  if [ -e "$RUN_FOLDER/.beads/$entry" ] || [ -L "$RUN_FOLDER/.beads/$entry" ]; then
    refuse "$RUN_FOLDER/.beads/$entry exists; remove it"
  fi
done

for variable in ${!BEADS_@} ${!BD_@}; do
  [ "$variable" = BD_DISABLE_METRICS ] || unset "$variable"
done
export BEADS_DIR="$RUN_FOLDER/.beads"
cd "$RUN_FOLDER"
exec "$REAL_BD" "$@" < /dev/null
