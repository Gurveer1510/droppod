#!/bin/sh
set -eu
conf=/etc/coturn/turnserver.conf
secret=$(cat /run/secrets/turn_secret)
[ "${#secret}" -ge 32 ] || { echo 'TURN secret is missing or too short' >&2; exit 1; }
if grep -Eq 'YOUR_|REPLACE_|example\.com' "$conf"; then echo 'Finalize TURN configuration before starting' >&2; exit 1; fi
matched=0
while IFS= read -r line; do
 if [ "$line" = "static-auth-secret=$secret" ]; then matched=1; fi
done < "$conf"
[ "$matched" = 1 ] || { echo 'TURN signing secrets do not match' >&2; exit 1; }
test -r /run/turn-tls/fullchain.pem && test -r /run/turn-tls/privkey.pem || { echo 'TURN TLS certificate/key unavailable' >&2; exit 1; }
unset secret
exec turnserver -c "$conf"
