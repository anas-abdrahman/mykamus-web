#!/bin/sh
# Runs the server that scripts/build.sh built, once there is one; nodemon restarts it when a new build is in place.
# `exec` keeps the server in the dev process group, so stopping `npm run dev` stops it too.
until [ -x storage/framework/dev/server ]; do sleep 1; done
exec storage/framework/dev/server
