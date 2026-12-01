#!/bin/sh
# 参照实例入口：首次启动把种子库复制到持久卷，再链回 Django 期望的 BASE_DIR/db.sqlite3。
set -e
if [ ! -f /app/data/db.sqlite3 ]; then
  mkdir -p /app/data
  cp /app/seed/db.sqlite3 /app/data/db.sqlite3
fi
rm -f /app/backend/db.sqlite3
ln -s /app/data/db.sqlite3 /app/backend/db.sqlite3
exec "$@"
