#!/bin/sh
# Exercise orchestration with a fake docker; never contacts a host or registry.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
scratch="$root/work/deploy-test"
mkdir -p "$scratch/deploy" "$scratch/bin"
cp "$root/deploy/release.sh" "$scratch/deploy/release.sh"
cat > "$scratch/bin/docker" <<'MOCK'
#!/bin/sh
echo "$APP_IMAGE $*" >> "$MOCK_LOG"
case "$*" in *"exec -T"*) [ "${MOCK_HEALTH:-1}" = 1 ];; *) exit 0;; esac
MOCK
cat > "$scratch/bin/sleep" <<'MOCK'
#!/bin/sh
exit 0
MOCK
chmod +x "$scratch/bin/docker" "$scratch/bin/sleep"
export PATH="$scratch/bin:$PATH" MOCK_LOG="$scratch/calls" MOCK_HEALTH=1
: > "$MOCK_LOG"
printf 'DOMAIN=files.test.invalid\nAPP_IMAGE=old\n' > "$scratch/.env"
first=ghcr.io/test/dropfile@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
second=ghcr.io/test/dropfile@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
sh "$scratch/deploy/release.sh" "$first"
grep -Fqx "APP_IMAGE=$first" "$scratch/.env"
grep -Fqx 'DOMAIN=files.test.invalid' "$scratch/.env"
export MOCK_HEALTH=0
if sh "$scratch/deploy/release.sh" "$second"; then echo 'Failure incorrectly succeeded' >&2; exit 1; fi
grep -Fqx "APP_IMAGE=$first" "$scratch/.env"
grep -Fq "$first compose up -d --no-build app" "$MOCK_LOG"
if sh "$scratch/deploy/release.sh" latest; then echo 'Mutable image accepted' >&2; exit 1; fi
echo 'Release helper success, rollback and invalid-input checks passed (mock Docker).'
