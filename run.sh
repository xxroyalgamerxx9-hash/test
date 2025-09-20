#!/bin/bash

# Exit the script if any command fails
set -e

cleanup() {
  docker rm -v -f go-indexes-generator >/dev/null 2>&1 || true
}

# Call cleanup on exit
trap cleanup EXIT

cleanup || true

if [ -f indexes.sql ]; then
  rm indexes.sql
fi

touch indexes.sql

docker build . -t goindexes

docker run --env-file ./.env --network analytics --name go-indexes-generator -v ./indexes.sql:/indexes.sql goindexes