#!/bin/sh
# Starts the page renderer for search engines beside the server. If it stops, pages are rendered in the browser instead.
set -e

node bootstrap/ssr/app.js &

./mykamus-web migrate --force

exec ./mykamus-web
