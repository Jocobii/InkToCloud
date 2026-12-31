#!/bin/sh
# Installs or updates InkToCloud on a tablet connected with the USB cable.
#
# It writes only the program. Everything is checked before the version that is
# already on the tablet is replaced.
set -eu

HERE=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/tablet.sh
. "$HERE/tablet.sh"

# Add a model or version only after running docs/technical/device-tests.md on it.
TESTED_MODEL='reMarkable Ferrari'
TESTED_NAME='reMarkable Paper Pro'
TESTED_VERSIONS='3.29.1.0'

usage() {
  cat <<'TEXT'
Usage: ./install.sh [options]

  --program FILE   Install this file instead of the one next to the script
  --help           Show this help
TEXT
}

main() {
  program=$HERE/inktocloud
  from_release=yes
  while [ $# -gt 0 ]; do
    case $1 in
      --program)
        [ $# -ge 2 ] || fail '--program needs a file'
        program=$2
        from_release=no
        shift
        ;;
      --help | -h)
        usage
        return
        ;;
      *)
        usage >&2
        exit 2
        ;;
    esac
    shift
  done

  check_program
  open_connection
  check_tablet
  explain_risk
  install_program
  if [ "$connected" = no ]; then
    connect_to_drive
  fi
  back_up
}

checksum() {
  if command -v sha256sum >/dev/null; then
    sha256sum <"$1"
  else
    shasum -a 256 <"$1"
  fi | cut -d ' ' -f 1
}

check_program() {
  [ -f "$program" ] || fail "$program does not exist"
  sum=$(checksum "$program")
  [ ${#sum} -eq 64 ] || fail 'could not calculate the checksum of the program'
  if [ "$from_release" = yes ]; then
    [ -f "$HERE/SHA256SUMS" ] || fail 'SHA256SUMS is missing; download the release again'
    grep -qx "$sum [ *]inktocloud" "$HERE/SHA256SUMS" ||
      fail 'the program does not match its checksum; download the release again'
    ok 'Download verified'
  fi
}

# check_tablet only reads. It sets connected and automatic.
check_tablet() {
  facts=$(on_tablet "
    cat /sys/devices/soc0/machine 2>/dev/null || tr -d '\\0' </proc/device-tree/model; echo
    sed -n 's/^IMG_VERSION=//p' /etc/os-release | tr -d '\"'; echo
    uname -m
    if [ -f $CONFIG_DIR/config.json ]; then echo connected=yes; else echo connected=no; fi
    if systemctl is-active --quiet inktocloud.timer; then echo automatic=yes; else echo automatic=no; fi
  " | sed '/^$/d') || fail 'could not read the tablet'
  model=$(say "$facts" | sed -n 1p)
  version=$(say "$facts" | sed -n 2p)
  machine=$(say "$facts" | sed -n 3p)
  connected=$(say "$facts" | sed -n 's/^connected=//p')
  automatic=$(say "$facts" | sed -n 's/^automatic=//p')
  if [ -z "$connected" ] || [ -z "$automatic" ]; then
    fail 'could not identify the tablet'
  fi

  is_tested=no
  if [ "$model" = "$TESTED_MODEL" ] && [ "$machine" = aarch64 ]; then
    for tested in $TESTED_VERSIONS; do
      if [ "$version" = "$tested" ]; then
        is_tested=yes
      fi
    done
  fi
  if [ "$is_tested" = yes ]; then
    ok "$model, system $version: tested"
    return
  fi
  # The program is built for one kind of processor and cannot run on another.
  [ "$machine" = aarch64 ] ||
    fail "this program cannot run on this tablet ($model, $machine). Nothing was changed"
}

# explain_risk tells the owner where InkToCloud was tested. It needs a yes the
# first time, and every time on a tablet that nobody has tested.
explain_risk() {
  if [ "$connected" = yes ] && [ "$is_tested" = yes ]; then
    return
  fi
  say
  say 'InkToCloud is an unofficial project in development.'
  say "Tested only on: $TESTED_NAME, system $TESTED_VERSIONS"
  say "Your tablet:    $model, system $version"
  if [ "$is_tested" = no ]; then
    say
    say 'WARNING: nobody has tested InkToCloud on your tablet. It may not work, or cause'
    say 'problems that we do not know about. Automatic backups will stay off.'
  fi
  say
  say 'It copies all your notebooks, PDFs and ebooks to your own Google Drive.'
  say 'Keep another copy of what is important. You install it at your own risk.'
  require_yes
}

# install_program replaces the program only once the new one is complete and
# runs. A failure before that leaves the earlier version working.
install_program() {
  send_to_tablet "cat >$PROGRAM.new && chmod 700 $PROGRAM.new" <"$program" ||
    fail 'the program could not be copied; the earlier version was not changed'
  copied=$(on_tablet "sha256sum $PROGRAM.new 2>/dev/null || openssl dgst -sha256 -r $PROGRAM.new" |
    cut -d ' ' -f 1) || copied=
  if [ "$copied" != "$sum" ] || ! new_version=$(on_tablet "$PROGRAM.new version"); then
    on_tablet "rm -f $PROGRAM.new" || true
    fail 'the copy does not work on the tablet; the earlier version was not changed'
  fi
  if [ "$automatic" = yes ]; then
    on_tablet "$PROGRAM.new unschedule" ||
      fail 'automatic backups could not be stopped; the earlier version was not changed'
  fi
  on_tablet "mv $PROGRAM.new $PROGRAM" || fail 'the program could not be replaced'
  ok "Program copied and verified: $new_version"
}

connect_to_drive() {
  say
  say 'In Google Apps Script, run setup to get a code.'
  ask_on_tablet "$PROGRAM connect" ||
    fail 'the program is installed but not connected; run this script again to continue'
  ok 'Connected to your Drive'
}

back_up() {
  say
  say 'Backing up. The first time can take several minutes.'
  problems=no
  on_tablet "$PROGRAM run" || problems=yes

  if [ "$is_tested" = yes ]; then
    if [ "$automatic" = yes ] || confirm 'Turn on automatic backups until the tablet restarts?'; then
      on_tablet "$PROGRAM schedule --until-restart" || problems=yes
    fi
  fi
  say
  [ "$problems" = no ] || fail 'InkToCloud is installed, but something above needs your attention'
  ok 'Done. You can unplug the cable.'
}

main "$@"
