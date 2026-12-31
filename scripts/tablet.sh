# Shared by the other scripts. It is not meant to be run directly.
# shellcheck shell=sh disable=SC2034

# The address of the tablet when it is connected with the USB cable.
TABLET=${INKTOCLOUD_TABLET:-root@10.11.99.1}

GUIDES=https://github.com/Jocobii/InkToCloud/blob/main/docs

PROGRAM=/home/root/inktocloud
CONFIG_DIR=/home/root/.config/inktocloud
DATA_DIR=/home/root/.local/share/inktocloud

say() { printf '%s\n' "$*"; }
ok() { printf '✓ %s\n' "$*"; }
fail() {
  printf '\nError: %s\n' "$*" >&2
  exit 1
}

# confirm asks a question and succeeds only if the answer is yes.
confirm() {
  printf '%s [y/N] ' "$1"
  read -r answer || answer=
  case $answer in
    y | Y | yes | YES | Yes) return 0 ;;
    *) return 1 ;;
  esac
}

# require_yes asks for the whole word, for decisions that must not be a slip.
require_yes() {
  printf 'Type yes to continue: '
  read -r answer || answer=
  [ "$answer" = yes ] || fail 'nothing was changed'
}

# open_connection asks for the password once. The other commands reuse the
# connection. SSH reads the password itself, so these scripts never see it.
open_connection() {
  SOCKET_DIR=$(mktemp -d /tmp/inktocloud.XXXXXX) || fail 'could not create a temporary folder'
  trap close_connection EXIT
  trap 'exit 130' HUP INT TERM
  say 'Connect the tablet with the USB cable and unlock it.'
  say 'Type its password if asked. Nothing appears while you type.'
  ssh -o ControlMaster=yes -o ControlPath="$SOCKET_DIR/ssh" -o ControlPersist=600 \
    -o ConnectTimeout=10 -o ServerAliveInterval=15 "$TABLET" true ||
    fail "could not connect to the tablet; see $GUIDES/help/troubleshooting.md"
}

close_connection() {
  ssh -o ControlPath="$SOCKET_DIR/ssh" -O exit "$TABLET" 2>/dev/null || true
  rm -f "$SOCKET_DIR/ssh"
  rmdir "$SOCKET_DIR" || true
}

# on_tablet runs a command on the tablet with nothing to read from.
on_tablet() {
  ssh -n -o ControlPath="$SOCKET_DIR/ssh" -o BatchMode=yes "$TABLET" "$1"
}

# send_to_tablet runs a command on the tablet that reads this script's input.
send_to_tablet() {
  ssh -o ControlPath="$SOCKET_DIR/ssh" -o BatchMode=yes "$TABLET" "$1"
}

# ask_on_tablet runs a command on the tablet that asks the owner something.
ask_on_tablet() {
  ssh -t -o ControlPath="$SOCKET_DIR/ssh" -o BatchMode=yes "$TABLET" "$1"
}
