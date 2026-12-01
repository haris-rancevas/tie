#!/bin/bash
repo=$(cd "$(dirname "$0")/../.." && pwd)
rm -rf /tmp/tie-demo-config /tmp/demo
git clone -q "$repo" /tmp/demo/tie
cd /tmp/demo/tie || exit 1
export BASH_SILENCE_DEPRECATION_WARNING=1 XDG_CONFIG_HOME=/tmp/tie-demo-config PATH="$repo:$PATH" PS1='$ '
stty rows 36 cols 140
clear
exec bash --norc --noprofile
