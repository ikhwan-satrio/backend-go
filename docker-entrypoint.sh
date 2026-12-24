#!/bin/sh
set -e

case "$1" in
./backend-go | backend-go)
	if [ "${RUN_MIGRATIONS:-false}" = "true" ]; then
		./backend-go migrate
	fi
	;;
esac

exec "$@"
