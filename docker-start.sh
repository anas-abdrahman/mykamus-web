#!/bin/sh
# Starts the page renderer for search engines beside the server. If it stops, pages are rendered in the browser instead.
set -e

./mykamus migrate --force
# Fills a new database with the shipped dictionary; does nothing once it has words.
./mykamus dictionary:import

node bootstrap/ssr/app.js &

exec ./mykamus
