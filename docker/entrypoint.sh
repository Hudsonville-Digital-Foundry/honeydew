#!/bin/sh
# Starts Honeydew. The app key lives in the storage volume next to the database, so a new container
# picks up where the last one stopped. Arguments run a command instead, such as member:password.
set -e

key_file=storage/app/.app_key

if [ -z "${APP_KEY:-}" ]; then
    [ -s "$key_file" ] || (umask 077 && honeydew key:generate --show > "$key_file")
    APP_KEY=$(cat "$key_file")
    export APP_KEY
fi

[ "$#" -gt 0 ] && exec honeydew "$@"

honeydew migrate --force
exec honeydew
