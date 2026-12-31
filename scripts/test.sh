#!/bin/sh
# Tests the scripts with a pretend tablet: a folder and a false ssh command.
# Usage: ./scripts/test.sh
set -u

SCRIPTS=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
WORK=$(mktemp -d /tmp/inktocloud-test.XXXXXX)
trap 'rm -rf "$WORK"' EXIT
failures=0

# reset creates a tested tablet without InkToCloud, and a downloaded release.
reset() {
  rm -rf "${WORK:?}"/*
  HOME_DIR=$WORK/home/root
  mkdir -p "$WORK/bin" "$WORK/release" "$HOME_DIR/.config" \
    "$HOME_DIR/.local/share/remarkable/xochitl"
  echo ink >"$HOME_DIR/.local/share/remarkable/xochitl/a.metadata"
  printf 'reMarkable Ferrari\n' >"$WORK/machine"
  printf 'VERSION_ID=6.0.112\nIMG_VERSION="3.29.1.0"\n' >"$WORK/os-release"

  # Runs the command here, with the tablet's paths moved to the work folder.
  cat >"$WORK/bin/ssh" <<TEXT
#!/bin/sh
while [ \$# -gt 0 ]; do
  case \$1 in
    -o) shift 2 ;;
    -O) exit 0 ;;
    -n) exec </dev/null; shift ;;
    -t) shift ;;
    *) break ;;
  esac
done
[ ! -e "$WORK/offline" ] || exit 255
command=\$(printf '%s' "\$2" | sed -e 's#/home/root#$HOME_DIR#g' \
  -e 's#/sys/devices/soc0/machine#$WORK/machine#g' -e 's#/etc/os-release#$WORK/os-release#g')
case \$command in
  'cat >'*) [ ! -e "$WORK/cut" ] || { head -c 20 >"$HOME_DIR/inktocloud.new"; exit 0; } ;;
esac
exec sh -c "\$command"
TEXT
  printf '#!/bin/sh\necho aarch64\n' >"$WORK/bin/uname"
  printf '#!/bin/sh\n[ -e "%s/automatic" ]\n' "$WORK" >"$WORK/bin/systemctl"

  # A pretend program that writes down how it was called.
  cat >"$WORK/release/inktocloud" <<TEXT
#!/bin/sh
echo "\$*" >>"$WORK/calls"
case \$1 in
  connect) read -r url; echo "\$url" >"$WORK/url"; mkdir -p "$HOME_DIR/.config/inktocloud"
    echo key >"$HOME_DIR/.config/inktocloud/config.json" ;;
  run) mkdir -p "$HOME_DIR/.local/share/inktocloud/tmp"
    echo {} >"$HOME_DIR/.local/share/inktocloud/state.json"; [ ! -e "$WORK/run-fails" ] ;;
esac
TEXT
  chmod +x "$WORK"/bin/* "$WORK/release/inktocloud"
  cp "$SCRIPTS/install.sh" "$SCRIPTS/uninstall.sh" "$SCRIPTS/tablet.sh" "$WORK/release"
  (cd "$WORK/release" && { sha256sum inktocloud 2>/dev/null || shasum -a 256 inktocloud; } >SHA256SUMS)
}

# script runs a release script with the given answers and options.
script() {
  name=$1 answers=$2
  shift 2
  printf "$answers" | PATH="$WORK/bin:$PATH" "$WORK/release/$name" "$@" >"$WORK/output" 2>&1
  status=$?
}

installed() {
  : >"$WORK/calls"
  mkdir -p "$HOME_DIR/.config/inktocloud"
  echo key >"$HOME_DIR/.config/inktocloud/config.json"
  echo old >"$HOME_DIR/inktocloud"
}

# check NAME CONDITION... reports whether a condition holds.
check() {
  what=$1
  shift
  if "$@"; then
    echo "ok   $what"
  else
    echo "FAIL $what"
    sed 's/^/     | /' "$WORK/output"
    failures=$((failures + 1))
  fi
}
calls_are() { [ "$(tr '\n' ',' <"$WORK/calls" 2>/dev/null)" = "$1" ]; }
says() { grep -q -- "$1" "$WORK/output"; }
same() { cmp -s "$1" "$2"; }
unchanged() { [ "$(cat "$HOME_DIR/inktocloud")" = old ] && [ ! -e "$HOME_DIR/inktocloud.new" ]; }

reset
script install.sh 'yes\nhttps://example\ny\n'
check 'first install succeeds' [ "$status" = 0 ]
check 'it connects, backs up and turns on automatic backups' \
  calls_are 'version,connect,run,schedule --until-restart,'
check 'the owner can type the URL' [ "$(cat "$WORK/url")" = https://example ]

script install.sh 'n\n'
check 'an update asks for no URL' calls_are \
  'version,connect,run,schedule --until-restart,version,run,'
check 'an update succeeds' [ "$status" = 0 ]

reset
script install.sh 'n\n'
check 'refusing the risk changes nothing' [ "$status" = 1 -a ! -e "$HOME_DIR/inktocloud" ]

reset
installed
touch "$WORK/automatic"
script install.sh ''
check 'an update pauses automatic backups and turns them on again' \
  calls_are 'version,unschedule,run,schedule --until-restart,'
check 'an update replaces the program' same "$WORK/release/inktocloud" "$HOME_DIR/inktocloud"

reset
installed
echo x >>"$WORK/release/inktocloud"
script install.sh ''
check 'a changed download is refused' says 'does not match its checksum'
check 'and the earlier version stays' unchanged

reset
installed
touch "$WORK/cut" "$WORK/automatic"
script install.sh ''
check 'an incomplete copy is refused' [ "$status" = 1 ]
check 'and the earlier version stays, still scheduled' unchanged
check 'without stopping automatic backups' calls_are ''

reset
script install.sh 'y\n'
check 'a single y is not enough' [ "$status" = 1 -a ! -e "$HOME_DIR/inktocloud" ]
check 'the owner sees where it was tested' \
  says 'Tested only on: reMarkable Paper Pro, system 3.29.1.0'
check 'a tested tablet gets no warning' [ "$(grep -c WARNING "$WORK/output")" = 0 ]

for change in 'reMarkable Chiappa/machine' 'IMG_VERSION="3.30.0.0"/os-release'; do
  reset
  installed
  echo "${change%/*}" >"$WORK/${change##*/}"
  script install.sh '\n'
  check "an untested tablet gets a warning: ${change%/*}" says 'WARNING: nobody has tested'
  check 'and nothing changes without a yes' unchanged
  script install.sh 'yes\n'
  check 'after a yes it is installed without automatic backups' calls_are 'version,run,'
done

reset
installed
printf 'reMarkable 2.0\n' >"$WORK/machine"
printf '#!/bin/sh\necho armv7l\n' >"$WORK/bin/uname"
script install.sh 'yes\n'
check 'a tablet with another processor is refused' says 'cannot run on this tablet'
check 'and nothing changes there' unchanged

reset
touch "$WORK/offline"
script install.sh ''
check 'a tablet that is not connected is reported' says 'could not connect'

reset
installed
touch "$WORK/run-fails"
script install.sh 'n\n'
check 'a failed backup is reported' [ "$status" = 1 ]

reset
script install.sh 'yes\nhttps://example\ny\n'
echo mine >"$HOME_DIR/.local/share/inktocloud/mine.txt"
script uninstall.sh 'n\n'
check 'uninstalling needs a yes' [ -e "$HOME_DIR/inktocloud" ]
script uninstall.sh 'y\n'
check 'uninstalling succeeds' [ "$status" = 0 ]
check 'the program and the key are gone' \
  [ ! -e "$HOME_DIR/inktocloud" -a ! -e "$HOME_DIR/.config/inktocloud" ]
check 'files of others stay' [ -e "$HOME_DIR/.local/share/inktocloud/mine.txt" ]
check 'notebooks stay' [ -e "$HOME_DIR/.local/share/remarkable/xochitl/a.metadata" ]

echo
[ "$failures" = 0 ] && echo 'All passed.' || {
  echo "$failures failed."
  exit 1
}
