#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
image=${1:?Usage: sh deploy/release.sh ghcr.io/account/repo@sha256:DIGEST}
printf '%s\n' "$image" | grep -Eq '^ghcr\.io/[a-z0-9._/-]+@sha256:[a-f0-9]{64}$' || { echo 'Immutable GHCR digest required' >&2; exit 2; }
compose() {
 if [ "${WITH_TURN:-0}" = 1 ]; then docker compose -f compose.yaml -f compose.turn.yaml "$@"; else docker compose "$@"; fi
}
previous=''
if [ -f .release-image ]; then previous=$(cat .release-image); fi
export APP_IMAGE="$image"
compose config --quiet
compose pull app
compose up -d --no-build app
healthy=0
for n in 1 2 3 4 5 6 7 8 9 10; do
 if compose exec -T app wget -q -O /dev/null http://127.0.0.1:8080/healthz; then healthy=1; break; fi
 sleep 2
done
if [ "$healthy" = 1 ]; then
 if [ -f .env ]; then awk '!/^APP_IMAGE=/' .env > .env.release.tmp; else : > .env.release.tmp; fi
 printf 'APP_IMAGE=%s\n' "$image" >> .env.release.tmp
 chmod 600 .env.release.tmp
 mv .env.release.tmp .env
 printf '%s\n' "$image" > .release-image
 echo 'Health passed; run external WSS/file/relay smoke checks.'
 exit 0
fi
if [ -n "$previous" ]; then
 printf '%s\n' "$previous" | grep -Eq '^ghcr\.io/[a-z0-9._/-]+@sha256:[a-f0-9]{64}$' || exit 3
 export APP_IMAGE="$previous"
 compose up -d --no-build app
 echo 'Health failed; restored previous image. Verify rollback health.' >&2
else echo 'Health failed; no previous digest. Operator action required.' >&2; fi
exit 1
