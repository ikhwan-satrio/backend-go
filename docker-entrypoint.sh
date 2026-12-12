#!/bin/sh
set -e

case "$1" in
./backend-go | backend-go)
	if [ "${RUN_MIGRATIONS:-false}" = "true" ]; then
		./backend-go migrate
	fi

	if [ "${SSR_EMBEDDED:-false}" = "true" ]; then
		(
			while true; do
				bun static/ssr/ssr.js || true
				sleep 1
			done
		) &

		i=0
		while [ "$i" -lt 100 ]; do
			if bun -e "fetch('http://127.0.0.1:13714/').then(() => process.exit(0)).catch(() => process.exit(1))" 2>/dev/null; then
				break
			fi
			sleep 0.2
			i=$((i + 1))
		done
	fi
	;;
esac

exec "$@"
