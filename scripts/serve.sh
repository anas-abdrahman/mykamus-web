#!/bin/sh
# Builds and runs the server for `npm run dev`, which restarts this whenever a Go or SQL file changes.
set -e

# Go installed by EnvKit is not on the PATH of every shell.
command -v go >/dev/null 2>&1 || PATH="$HOME/Library/Application Support/envkit/services/go/1.27.1/bin:$PATH"

go build -o tmp/mykamus ./cmd/mykamus
./tmp/mykamus migrate
exec ./tmp/mykamus serve
