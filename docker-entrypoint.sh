#!/bin/sh
set -e

mkdir -p "$DC_ACCOUNTS_PATH"

exec bridge "$@"
