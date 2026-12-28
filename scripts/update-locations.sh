#!/usr/bin/env bash
# Regenerates internal/locations/locations.txt from the latest ao-bin-dumps
# on GitHub (https://github.com/ao-data/ao-bin-dumps).
set -eo pipefail

cd "$(dirname "$0")/.."
url=https://raw.githubusercontent.com/ao-data/ao-bin-dumps/master/formatted/world.txt
out=internal/locations/locations.txt

# Only keep the IDs normalizeLocationID (client/listener.go) lets through:
# numeric zones, Smuggler's Dens, Antiquarian's Dens and Caerleon's second
# market. Everything else in the dump is instances, islands and test maps.
# Goes through a temp file so a failed download leaves the old list alone.
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 3 --max-time 60 "$url" |
  sed -E 's/[[:space:]]+$//' |
  grep -E '^([0-9]{3,6}|BLACKBANK-[^:]+|[^:]+-HellDen|[^:]+-Auction2): .' |
  LC_ALL=C sort -u > "$tmp"
cat "$tmp" > "$out"

echo "Wrote $(wc -l < "$out" | tr -d ' ') locations to $out"
