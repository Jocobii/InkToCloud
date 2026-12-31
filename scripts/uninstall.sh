#!/bin/sh
# Removes InkToCloud from a tablet connected with the USB cable.
#
# It deletes only files that InkToCloud created, one by one. Notebooks and the
# backups in Drive are not touched.
set -eu

HERE=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/tablet.sh
. "$HERE/tablet.sh"

open_connection
confirm 'Remove InkToCloud from this tablet? Your notebooks and backups are kept.' ||
  fail 'nothing was changed'

on_tablet "
  if [ -x $PROGRAM ]; then
    $PROGRAM disconnect || exit 1
  elif systemctl is-active --quiet inktocloud.timer; then
    echo 'Automatic backups are on but the program is missing. Restart the tablet and try again.' >&2
    exit 1
  fi
  rm -f $PROGRAM $PROGRAM.new $CONFIG_DIR/config.json $CONFIG_DIR/.config.json-* \
    $DATA_DIR/state.json $DATA_DIR/.state.json-* $DATA_DIR/lock $DATA_DIR/measurements.csv \
    $DATA_DIR/tmp/archive-* || exit 1
  for folder in $DATA_DIR/tmp $DATA_DIR $CONFIG_DIR; do
    if [ -d \$folder ]; then
      rmdir \$folder || echo \"\$folder was kept because it has other files.\" >&2
    fi
  done
" || fail 'InkToCloud could not be removed completely'

ok 'InkToCloud was removed from the tablet.'
say "To close it in Google too, see $GUIDES/help/uninstall.md"
