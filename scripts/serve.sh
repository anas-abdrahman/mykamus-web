#!/bin/sh
# Builds and runs the server during development. nodemon restarts it when a Go file changes. `exec` keeps the server
# in the dev process group, so stopping `npm run dev` stops it too.
set -e
go build -o storage/framework/dev/server .
exec storage/framework/dev/server
