# Production Deployment

Install Docker Compose, Git, Make, and OpenSSL:

```sh
git clone https://github.com/dgyurics/marketly.git
cd marketly
make prod
```

First run creates `deploy/prod/.env` and JWT keys. Back them up with the database and images.

Log in with `admin@marketly.com` / `admin` and change the password. Existing administrators are unchanged.

## HTTPS

Point your domain at the server. Use Caddy or Nginx for HTTPS, proxying to port **8080**. Set `BASE_URL` in `deploy/prod/.env` to your HTTPS address and run `make prod`.

For LAN access, set `BASE_URL` to your LAN address, e.g. `http://192.168.1.10:8080`. Change `MARKETLY_LISTEN` to use a different port.

## Update

```sh
git pull --ff-only
make prod
```

This pulls the latest published application images and restarts changed containers. Database and images persist in Docker volumes. Published images are updated when a release tag is built, so wait for the release build to finish before updating.

## Optional services

Edit `deploy/prod/.env`, then run `make prod`:

- **Stripe:** set `STRIPE_ENABLED=true` and the Stripe keys. Set the webhook URL to `BASE_URL/api/payment/events`.
- **Email:** set `MAIL_ENABLED=true` and your SMTP settings.
- **Background removal:** set `IMAGE_TRANSFORM_ENABLED=true` and `COMPOSE_PROFILES=rembg`. The first build may take several minutes.
