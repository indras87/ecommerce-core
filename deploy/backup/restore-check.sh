#!/bin/sh
# Pulihkan backup ke database sementara dan bandingkan jumlah baris semua tabel.
# Tanpa argumen: membuat backup baru dulu. Jalankan saat toko sepi.
set -eu
file=${1:-}
if [ -z "$file" ]; then
  file=$(mktemp)
  pg_dump -Fc -f "$file"
fi
db=restore_check_$$
createdb "$db"
trap 'dropdb --if-exists "$db"' EXIT
pg_restore --no-owner -d "$db" "$file"
count() {
  psql -d "$1" -Atc "select format('select %L, count(*) from %I;', tablename, tablename) from pg_tables where schemaname='public' order by tablename" | psql -d "$1" -At
}
if [ "$(count "${PGDATABASE}")" = "$(count "$db")" ]; then
  echo "pemulihan cocok: $(count "$db" | wc -l | tr -d ' ') tabel"
else
  echo "BERBEDA antara database dan hasil pemulihan" >&2
  exit 1
fi
