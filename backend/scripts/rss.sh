#!/bin/sh
# Usage: scripts/rss.sh <port>
# Sends 200 GET /login to the container publishing <port>, then prints its
# memory usage in KB as `docker stats` reports it. Uses localhost because
# production TrustHosts only answers APP_URL's host.
set -eu

port=${1:?usage: scripts/rss.sh <port>}
container=$(docker ps -q --filter "publish=$port" | head -n 1)
[ -n "$container" ] || { echo "no running container publishes port $port" >&2; exit 1; }

i=0
while [ "$i" -lt 200 ]; do
	curl -fsS -o /dev/null "http://localhost:$port/login"
	i=$((i + 1))
done

usage=$(docker stats --no-stream --format '{{.MemUsage}}' "$container" | cut -d/ -f1 | tr -d ' ')
awk -v u="$usage" 'BEGIN {
	n = u + 0; unit = u; sub(/^[0-9.]+/, "", unit)
	f = (unit == "GiB") ? 1048576 : (unit == "MiB") ? 1024 : (unit == "KiB") ? 1 : (unit == "B") ? 1/1024 : -1
	if (f < 0) { print "unknown unit: " u > "/dev/stderr"; exit 1 }
	printf "%d\n", n * f
}'
