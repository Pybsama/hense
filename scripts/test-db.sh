#!/bin/sh
set -eu
export HENSE_TEST_DATABASE="$(sed -n 's/^DATABASE_URL=//p' .env)"
test -n "$HENSE_TEST_DATABASE"
go test -count=1 -v ./reader
