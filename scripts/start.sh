#!/bin/sh
set -eu
sh setup.sh
docker compose up -d --wait db
arch=$(docker info --format '{{.Architecture}}')
case "$arch" in
  aarch64|arm64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *) echo "Unsupported local architecture $arch"; exit 1 ;;
esac
mkdir -p .local storage/uploads
docker compose build web
docker compose up -d mail
docker compose up -d --force-recreate inspector
GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -o .local/app .
GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -o .local/media ./cmd/media
docker compose up -d --force-recreate media
npm run build:ssr
docker compose up -d --force-recreate --no-deps ssr web
curl --fail --silent --show-error --retry 20 --retry-delay 1 --retry-connrefused --output /dev/null "http://localhost:${HENSE_PORT:-8097}/"
