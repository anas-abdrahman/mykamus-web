#!/bin/sh
# Builds the server during development beside the one that is running, and swaps it in only when the build works:
# the running server keeps answering while Go compiles, and a change that does not compile leaves it running.
# Writing server.built tells the watcher in package.json (dev:server) to restart onto the new build.
set -e
mkdir -p storage/framework/dev
go build -o storage/framework/dev/server.next .
mv -f storage/framework/dev/server.next storage/framework/dev/server
date > storage/framework/dev/server.built
echo "Built. Restarting the server on the new build."
