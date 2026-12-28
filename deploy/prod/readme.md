# Production Deployment

Install Docker with Compose, Git, Make, and OpenSSL. Run these commands on your server:

```sh
git clone https://github.com/dgyurics/marketly.git
cd marketly
make prod
```

The first run creates `deploy/prod/.env` and JWT keys automatically. Keep these files with your backups: they must be restored alongside the database and images. For email links and Stripe redirects, set `BASE_URL` in `deploy/prod/.env` to your public address and restart with `make prod`.

On first run, log in with `admin@marketly.com` / `admin` and change the password. These defaults are used only when the database has no administrator; existing installations keep their current credentials.

## HTTPS

Point your domain to the server. Use a reverse proxy such as Caddy or Nginx to provide HTTPS and forward requests to port **8080**. Set `BASE_URL` to your HTTPS address.

For LAN access, use an address such as `http://192.168.1.10:8080`. Change `MARKETLY_LISTEN` in `.env` to use a different port.

## Update

```sh
git pull
make prod
```

Database contents and uploaded images are preserved in Docker volumes.

## Optional services

Edit `deploy/prod/.env`, then run `make prod`:

- **Stripe:** set `STRIPE_ENABLED=true`, `STRIPE_SECRET_KEY`, `STRIPE_PUBLISHABLE_KEY`, and `STRIPE_WEBHOOK_SIGNING_SECRET`. Configure Stripe's webhook URL as `BASE_URL/api/payment/events`.
- **Email:** set `MAIL_ENABLED=true` and your SMTP settings.
- **Background removal:** set `IMAGE_TRANSFORM_ENABLED=true` and `COMPOSE_PROFILES=rembg`. The first build downloads the model and can take several minutes.
