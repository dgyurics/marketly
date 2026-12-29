#!/bin/bash

set -e

if [ ! -f deploy/prod/docker-compose.yaml ] || [ ! -f go.mod ]; then
    echo 'Run from project root.' >&2
    exit 1
fi

backup_dir="marketly-backup-$(date +%Y%m%d-%H%M%S)"
mkdir "$backup_dir"

docker compose -f deploy/prod/docker-compose.yaml exec -T postgres \
    sh -c 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$backup_dir/database.dump"
docker compose -f deploy/prod/docker-compose.yaml exec -T api \
    tar czf - -C /images . > "$backup_dir/images.tar.gz"
cp deploy/prod/.env deploy/prod/private.pem deploy/prod/public.pem "$backup_dir/"

echo "Backup saved to $backup_dir"
