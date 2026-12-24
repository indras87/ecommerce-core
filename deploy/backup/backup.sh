#!/bin/sh
# Backup harian: tulis dengan nama sementara, baru diganti nama supaya yang terputus tidak dikira utuh.
set -eu
dir=${BACKUP_DIR:-/backups}
file="$dir/toko-$(date +%Y%m%d-%H%M%S).dump"
pg_dump -Fc -f "$file.tmp"
pg_restore -l "$file.tmp" >/dev/null
mv "$file.tmp" "$file"
find "$dir" -name 'toko-*.dump' -mtime +14 -delete
if [ -n "${BACKUP_REMOTE:-}" ]; then
  rclone --config /etc/rclone.conf copy "$file" "$BACKUP_REMOTE"
fi
# Ping hanya setelah semuanya berhasil; layanan pengingat memberi tahu bila tidak datang.
if [ -n "${BACKUP_PING_URL:-}" ]; then curl -fsS -m 20 "$BACKUP_PING_URL" >/dev/null; fi
echo "backup selesai: $file"
