#!/bin/sh
# Starts the page renderer for search engines beside the server. If it stops, pages are rendered in the browser instead.
set -e

# Seeding fills a new database: the first admin and the shipped dictionary. Once it has them it does nothing.
./mykamus migrate --force --seed

node bootstrap/ssr/app.js &

exec ./mykamus
