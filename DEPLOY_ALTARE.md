# Deploying govd on Altare (Always Free)

Altare's Always Free team includes 4 GB RAM, 125% CPU, 15 GB disk, 1 server slot and 1 Postgres instance. The bot runs as a Docker App from the prebuilt image `ghcr.io/salehtz/govd:latest` and stores its state in Altare's managed Postgres.

## Prerequisites

- An Altare account and team: https://console.altare.gg
- The `altr` CLI, signed in: `altr login`
- A Telegram bot token from [@BotFather](https://t.me/BotFather)
- Your Telegram user ID (optional, for `ADMINS` / `WHITELIST`) — e.g. from [@userinfobot](https://t.me/userinfobot)

## Deploy with the CLI

1. Create the Postgres database (free team gets one):

   ```bash
   altr postgres create govd-db
   ```

2. Create the Docker App with your variables:

   ```bash
   altr docker create govd ghcr.io/salehtz/govd:latest \
     -e BOT_TOKEN=123456:ABC-your-token \
     -e ADMINS=123456789 \
     -e MAX_FILE_SIZE=1000 \
     -e CACHING=true
   ```

   Optional variables: `WHITELIST`, `PROXY`, `MAX_DURATION`, `CONCURRENT_UPDATES`, `LOG_LEVEL`, `DEFAULT_LANGUAGE`, captions, etc. See `.env.example`.

3. Attach the database. This sets `DATABASE_URL` (and friends) on the app and redeploys it:

   ```bash
   altr postgres attach govd-db govd
   ```

   govd reads `DATABASE_URL` directly, so the separate `DB_*` variables are not needed.

4. Watch the logs until it says the bot started:

   ```bash
   altr logs govd --follow
   ```

5. Message your bot on Telegram.

## Deploy from the console

1. **Storage → Postgres** → create a database (e.g. `govd-db`).
2. **Apps → New app → Docker image**, image `ghcr.io/salehtz/govd:latest` (public, no registry login needed).
3. Add variables: `BOT_TOKEN` (required), `ADMINS`, `MAX_FILE_SIZE`, `CACHING`, ... Then create the app.
4. On the database's **Connect to app** page, connect it to the app. `DATABASE_URL` is set and the app redeploys.
5. Check **Logs** in the console.

## Updating

Every push to `SalehTZ/govd` `main` builds and publishes `ghcr.io/salehtz/govd:latest` (GitHub Actions, `.github/workflows/docker.yml`).

```bash
altr docker redeploy govd
# or create the app with --auto-update to redeploy when the tag changes
```

## Notes

- No port is needed: leave the Docker App port empty (it is a worker, not a web service). If you want a `/metrics` endpoint, set `METRICS_PORT=8080` and the app's port to `8080`.
- Downloads go to `/app/downloads` inside the container and are cleaned up after sending.
- On Always Free, a team has one app slot — the bot uses it (the Postgres instance is counted separately).
