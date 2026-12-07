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

# The scheduler sends reminders. It's started again if it stops, and stops with the server.
(
    trap 'kill "$child" 2>/dev/null; exit 0' TERM
    while :; do
        honeydew schedule:work > /dev/null &
        child=$!
        wait "$child" || true
        sleep 5
    done
) &
scheduler=$!

honeydew &
server=$!
trap 'kill -TERM "$server" "$scheduler" 2>/dev/null' TERM INT
set +e
wait "$server"
status=$?
# The first wait ends when the signal arrives; the second lets the server finish its requests...
wait "$server" 2>/dev/null
kill -TERM "$scheduler" 2>/dev/null
exit "$status"
