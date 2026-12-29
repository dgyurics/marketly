# Production deployment

Install Docker with Compose, Git, Make, and OpenSSL. Then run:

```sh
git clone https://github.com/dgyurics/marketly.git
cd marketly
make prod
```

The first run creates `deploy/prod/.env`, JWT keys, and the application containers.

Open `http://localhost:8080` on the server (or use its reachable address), log in with `admin@marketly.com` / `admin`, and change the password. Existing administrators are unchanged.

## Update an existing site

From the project root:

```sh
git pull --ff-only
make prod
```

`make prod` pulls the latest published images and recreates containers when needed.

## Back up

From the project root, back up the running database, uploaded images, configuration, and keys:

```sh
./deploy/scripts/backup.sh
```

The script saves the backup in the current directory. Changes during the backup may leave the database and images out of sync.

## Restore

From the project root, restore a backup from this installation:

```sh
./deploy/scripts/restore.sh marketly-backup-YYYYMMDD-HHMMSS
```

This replaces the current database, uploaded images, configuration, and keys. The app is stopped during the restore. The running PostgreSQL service must use the same database and credentials as the backup. If the restore fails, the app remains stopped; resolve the error and rerun it.

## HTTPS

Point your domain at the server and use Caddy or Nginx for HTTPS, proxying to port **8080**. Set `BASE_URL` in `deploy/prod/.env` to your HTTPS address, then run `make prod`.

For LAN access, use a stable hostname that resolves to the server. Set `BASE_URL` in `deploy/prod/.env` to that address, for example `http://marketly.local:8080`. Set `MARKETLY_LISTEN` to use a different port.

## Optional services

Setup instructions for Stripe, email, rembg, the AI assistant, and AI images are coming soon.
