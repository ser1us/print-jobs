# Running Print Jobs on the NAS

The app runs in Docker. Tailscale Funnel gives it a public https address, so no port has to be opened on the router.

## Before the first time

1. **Tailscale** ([admin console](https://login.tailscale.com/admin))
   - DNS: MagicDNS and HTTPS certificates are on.
   - Access controls: Funnel is in the policy ("Add Funnel to policy").
   - Settings, Keys: create an auth key and put it in `TS_AUTHKEY` in `.env.production`.
2. **NAS**
   - Install Docker from the App Center.
   - Control Panel, Terminal: turn on SSH.

## Install and update

Run this on the computer, not on the NAS. It does both:

    ./deploy/deploy.sh user@nas-address

The first time, it ends with a link to set the owner's password. The link works once, for 7 days.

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

To get a new link for a forgotten owner password:

    sudo docker compose exec app /app/print-jobs owner:link --reset

People who forget theirs get a link from an admin, on the People page.
