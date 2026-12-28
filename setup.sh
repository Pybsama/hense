#!/bin/sh
set -eu
[ ! -e .env ] || exit 0
umask 077
pw=$(openssl rand -hex 18)
sed -e "s/^DB_PASSWORD=$/DB_PASSWORD=$pw/" -e "s/REPLACE/$pw/" -e "s/^APP_KEY=$/APP_KEY=base64:$(openssl rand -base64 32 | tr / A)/" .env.example > .env
