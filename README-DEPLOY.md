# Deploying Warmbly for FutureJobs

Single server, Docker Compose. Warmbly sends our sequence emails and replies; our backend calls its API.

**Status:** tested only on a developer laptop. No server deployment has been done, and the image build commands below have not been run (the local images were built another way). Do a staging deploy first.

Upstream guide: [deploy/README.md](deploy/README.md) and https://docs.warmbly.com/development/deployment-guide/

## 1. What differs from stock Warmbly

We are on release `v1.0.1` plus attachments on single emails (upstream PR #1401, not merged) and a per-mailbox daily send limit.

- `backend`, `consumer` and `web` must be built from our branch `rohit/unibox-compose-attachments`.
- All other services use the published `v1.0.1` images.
- Clone from our fork: https://github.com/futurejobs-ai/warmbly (public).

## 2. Server and DNS

- Linux server with Docker and Docker Compose 2.24 or newer.
- Suggested size: 4 GB RAM to run. Build images elsewhere (CI or a laptop); the Go build ran out of memory on a 4 GB Docker VM.
- Outbound SMTP and IMAP open (ports 465, 587, 993). Some cloud providers block these.
- Inbound: 80 and 443 only.
- DNS records pointing at the server:

| Domain (example) | Serves | Local port |
|---|---|---|
| `mail-app.example.com` | dashboard | 5173 |
| `mail-api.example.com` | API | 8080 |
| `mail-ws.example.com` | live updates | 4000 |
| `mail-track.example.com` | open and click tracking | 3000 |

## 3. Build and push our three images

From the branch, on a build machine (set the platform to match the server):

```bash
REG=<your-registry>/warmbly
TAG=v1.0.1-fj1
for s in backend consumer; do
  docker build --platform linux/amd64 -f deploy/docker/$s.Dockerfile -t $REG/$s:$TAG .
  docker push $REG/$s:$TAG
done
docker build --platform linux/amd64 -t $REG/web:$TAG web
docker push $REG/web:$TAG
```

## 4. Configure the server

Clone the fork, check out the branch, then **delete or replace `docker-compose.override.yml`** if it is the local development one.

`.env` next to `docker-compose.yml` (keep it out of git, `chmod 600`):

```bash
WARMBLY_TAG=v1.0.1
APP_ENV=prod
DEPLOYMENT_MODE=self_hosted

# Generate each once. Never reuse the defaults in the repo.
AUTH_SECRET=                  # openssl rand -hex 32
SECRET_KEY_BASE=              # openssl rand -hex 48
INTERNAL_API_TOKEN=           # openssl rand -hex 32
KMS_LOCAL_MASTER_KEY=         # openssl rand -base64 32
CREDENTIALS_ENCRYPTION_KEY=   # openssl rand -hex 32

APP_URL=https://mail-app.example.com
API_PUBLIC_URL=https://mail-api.example.com
WEBSOCKET_URL=wss://mail-ws.example.com/socket/websocket
PHX_HOST=mail-ws.example.com
TRACKING_DOMAIN=mail-track.example.com
CORS_ALLOW_ORIGINS=https://mail-app.example.com

UNIBOX_ATTACHMENTS=true
MAIL_TLS_INSECURE=false
```

**Back up `KMS_LOCAL_MASTER_KEY` and `CREDENTIALS_ENCRYPTION_KEY` in a password manager.** If they are lost, every connected mailbox must be connected again.

`docker-compose.override.yml`. The base file publishes Postgres (password `warmbly`), Redis and NATS on every network interface, so this binds everything to localhost:

```yaml
services:
  postgres: { ports: !override ["127.0.0.1:15432:5432"] }
  redis:    { ports: !override ["127.0.0.1:16379:6379"] }
  nats:     { ports: !override ["127.0.0.1:4222:4222"] }
  backend:  { image: "<your-registry>/warmbly/backend:v1.0.1-fj1", ports: !override ["127.0.0.1:8080:8080"] }
  consumer: { image: "<your-registry>/warmbly/consumer:v1.0.1-fj1" }
  forms:    { ports: !override ["127.0.0.1:8090:8090"] }
  portal:   { ports: !override ["127.0.0.1:8095:8095"] }
  tracking: { ports: !override ["127.0.0.1:3000:3000"] }
  realtime: { ports: !override ["127.0.0.1:4000:4000"] }
  web:      { image: "<your-registry>/warmbly/web:v1.0.1-fj1", ports: !override ["127.0.0.1:5173:80"], environment: { WEBSOCKET_URL: "wss://mail-ws.example.com/socket/websocket" } }
  admin:    { ports: !override ["127.0.0.1:5174:80"] }
```

HTTPS with Caddy (`/etc/caddy/Caddyfile`):

```
mail-app.example.com   { reverse_proxy 127.0.0.1:5173 }
mail-api.example.com   { reverse_proxy 127.0.0.1:8080 }
mail-ws.example.com    { reverse_proxy 127.0.0.1:4000 }
mail-track.example.com { reverse_proxy 127.0.0.1:3000 }
```

The admin panel stays on localhost; reach it with an SSH tunnel.

## 5. Start

```bash
docker compose pull --ignore-pull-failures
docker compose up -d --no-build
curl https://mail-api.example.com/health
docker compose exec backend warmblyctl setup-link   # one-time link to create the admin account
```

Database migrations run when the backend starts.

**Do not enable the `updater` profile.** It updates to upstream releases, which would remove our attachment support.

## 6. Connect Warmbly to our app

In the Warmbly dashboard:

1. Connect mailboxes (Gmail with an app password, or SMTP + IMAP; OAuth needs `BOX_GOOGLE_*` / `BOX_OUTLOOK_*` in `.env`).
2. Create an API key that can send, upload attachments, reply, and read mailboxes and the inbox.
3. Add a webhook to `https://<our-api>/api/v1/webhooks/warmbly/events` for `inbox.reply_received` and `deliverability.bounce`.

In our backend's environment:

```bash
WARMBLY_API_URL=https://mail-api.example.com   # no /v1
WARMBLY_API_KEY=
WARMBLY_WEBHOOK_SECRET=                        # shown when the webhook is created
WARMBLY_SEQUENCE_ENABLED=true                  # false sends sequences the old way again
# WARMBLY_SEND_MODE=instant                    # leave unset for smart scheduling
```

Then send one sequence email to your own address, with a PDF, and reply to it.

## Daily send limit

Set it per mailbox in the dashboard: **Mailboxes → (a mailbox) → Settings → Sending limits**, or `GET`/`PUT /v1/emails/{id}/send-limit`. Empty means the default. New (under 14 days) or unhealthy mailboxes get less than the number entered. The maximum is 500 for `gmail.com`, 300 for personal Outlook and 2000 otherwise.

## 7. Backups and upgrades

```bash
docker compose exec backend warmblyctl backup --out /data/blobs/warmbly.tar.gz
docker compose cp backend:/data/blobs/warmbly.tar.gz ./backups/
```

Run it daily and copy the file off the server.

To upgrade: back up, merge the new upstream release into our branch, rebuild the three images, change the tags, `docker compose up -d --no-build`. Our migrations are numbered `000482` and `000483`; if upstream uses the same numbers, renumber ours and test on a copy of the database first.

## 8. Known gaps before production

- Follow-ups sent by a sequence start a new email thread. Manual replies do thread.
- A queued (smart) email is not cancelled when the candidate replies or the sequence is paused.
- If Warmbly refuses a send at send time (daily limit), our app is not told.
- Automatic mailbox choice for single emails does not balance load.
- Bounce handling has not been tested.
