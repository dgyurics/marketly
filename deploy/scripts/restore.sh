#!/bin/bash

set -eo pipefail

if [ ! -f deploy/prod/docker-compose.yaml ] || [ ! -f go.mod ]; then
    echo 'Run from project root.' >&2
    exit 1
fi

if [ "$#" -ne 1 ]; then
    echo 'Usage: ./deploy/scripts/restore.sh <backup-directory>' >&2
    exit 1
fi

backup_dir=$1
for file in database.dump images.tar.gz .env private.pem public.pem; do
    if [ ! -f "$backup_dir/$file" ]; then
        echo "Missing backup file: $backup_dir/$file" >&2
        exit 1
    fi
done

tar tzf "$backup_dir/images.tar.gz" > /dev/null
restore_sql=$(mktemp)
trap 'rm -f "$restore_sql"' EXIT
docker compose -f deploy/prod/docker-compose.yaml up -d --wait postgres
docker compose -f deploy/prod/docker-compose.yaml exec -T postgres \
    pg_restore --no-owner --no-privileges -f - < "$backup_dir/database.dump" > "$restore_sql"

docker compose -f deploy/prod/docker-compose.yaml stop api web

{ echo 'DROP SCHEMA public CASCADE; CREATE SCHEMA public;'; cat "$restore_sql"; } |
    docker compose -f deploy/prod/docker-compose.yaml exec -T postgres \
        sh -c 'psql -X -1 -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'

docker compose -f deploy/prod/docker-compose.yaml run --rm --no-deps -T --entrypoint sh api \
    -c 'find /images -mindepth 1 -delete && tar xzf - -C /images' < "$backup_dir/images.tar.gz"

cp "$backup_dir/.env" "$backup_dir/private.pem" "$backup_dir/public.pem" deploy/prod/
docker compose -f deploy/prod/docker-compose.yaml up -d api web

echo 'Restore complete.'
