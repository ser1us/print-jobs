# Running Print Jobs on the NAS

The app runs in Docker. Tailscale Funnel gives it a public https address, so no port has to be opened on the router.

## Before the first time

1. **Tailscale** ([admin console](https://login.tailscale.com/admin))
   - DNS: MagicDNS and HTTPS certificates are on.
   - Access controls: Funnel is in the policy ("Add Funnel to policy").
   - Settings, Keys: create an auth key and put it in `TS_AUTHKEY` in `.env.production`.
2. **Google** ([credentials](https://console.cloud.google.com/apis/credentials))
   - Create an OAuth client ID of type "Web application".
   - Authorized redirect URI: `APP_URL` from `.env.production`, followed by `/auth/google/callback`.
   - Put the ID and secret in `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.
   - Publish the consent screen. While it's in testing, only the listed test users can log in.
3. **NAS**
   - Install Docker from the App Center.
   - Control Panel, Terminal: turn on SSH.

## Install and update

Run this on the computer, not on the NAS. It does both:

    ./deploy/deploy.sh user@nas-address

Set `NAS_PORT` for another SSH port, and `NAS_DIR` for another folder than `/volume1/docker/print-jobs`.

After the first install, open the `print-jobs` machine in the Tailscale console and choose "Disable key expiry".
Otherwise the address stops working after some months.

## On the NAS

Everything is in `/volume1/docker/print-jobs`. `data` holds the database and uploads, so include it in the NAS backup.
Each update first copies the database to `backups` and keeps the ten newest copies.

    cd /volume1/docker/print-jobs
    sudo docker compose ps
    sudo docker compose logs --tail 50 app
    sudo docker compose logs --tail 50 tailscale
