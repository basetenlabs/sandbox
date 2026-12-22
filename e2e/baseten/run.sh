#!/bin/sh
# Runs every compiled integration test package in /e2e against the sandbox API
# on localhost:8080, the tests' default. Exits non-zero when any package fails,
# after running them all.
status=0
for t in "$(dirname "$0")"/*.test; do
  echo "=== $(basename "$t" .test)"
  "$t" -test.v || status=1
done
exit $status
