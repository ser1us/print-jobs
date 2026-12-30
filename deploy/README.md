# Running Print Jobs with Docker Compose

The image works on Intel, AMD (amd64) and 64-bit ARM (arm64), and Docker picks the right one by itself. Tailscale
Funnel gives the app a public https address, so no port has to be opened on the router.

You need two files in one folder: [compose.yaml](compose.yaml) as it is, and `.env` with your settings.

## 1. Prepare Tailscale

In the [admin console](https://login.tailscale.com/admin):

- DNS: turn on MagicDNS and HTTPS certificates. The name of your tailnet is here too, like `example.ts.net`.
- Access controls: add Funnel to the policy ("Add Funnel to policy").
- Settings, Keys: create an auth key.

## 2. Write the settings

Copy [env.example](env.example) to a file named `.env` and fill it in. These are required: `APP_KEY`, `APP_URL`,
`TS_AUTHKEY`, `ADMIN_EMAILS` and `SPOOLMAN_URL`.

Set `INVITE_ONLY=true` if only people you invite may create an account.

Keep `.env` private, and keep the same `APP_KEY` for good.

## 3. Start it

### On a UGREEN NAS

1. Install Docker from the App Center.
2. Create the folder `docker/print-jobs` in the Files app and put `.env` in it.
3. In the Docker app, choose Project, Create. Name it `print-jobs` and choose that folder as the storage path.
4. Paste the contents of `compose.yaml` and start the project.

### In a terminal

    mkdir -p /volume1/docker/print-jobs && cd /volume1/docker/print-jobs
    curl -fLO https://raw.githubusercontent.com/ser1us/print-jobs/main/deploy/compose.yaml
    # put .env here
    sudo docker compose up -d

`setup` and `migrate` stop after a few seconds. That's normal: they only prepare the start.

## 4. Set the owner's password

Open the log of the `migrate` container, in the Docker app or with:

    sudo docker compose logs migrate

It has a link for each address in `ADMIN_EMAILS` that has no password yet. The link works once, for 7 days.
Restarting the project makes a new one.

The public address can take a few minutes to work the first time. When it does, open the `print-jobs` machine in the
Tailscale console and choose "Disable key expiry". Otherwise the address stops working after some months.

## Update

This keeps a copy of the data, because an update can change the database:

    cd /volume1/docker/print-jobs
    sudo docker compose pull
    sudo docker compose down
    sudo cp -a data "data-$(date +%F-%H%M%S)"
    sudo docker compose up -d

Delete old copies yourself when you no longer need them.

## Good to know

- `data` holds the database and the uploads, so include it in the NAS backup.
- If something doesn't work: `sudo docker compose ps` and `sudo docker compose logs --tail 50 app tailscale`.
- A new link for a forgotten owner password: `sudo docker compose exec app /app/print-jobs owner:link --reset`
- After changing `.env`, run `sudo docker compose up -d`. A plain restart keeps the old settings.
- Passkeys belong to the address in `APP_URL`. If it changes, people log in with their password and add new ones.
- Admins add their printers on the Printers page. An installation from before that page keeps the two printers that were
  built in.
- Browser notifications need nothing in `.env`. Everyone turns them on for each browser, on the account page or below a print's comments. On an iPhone or iPad the site must be on the Home Screen first. They are signed with a key made from `APP_KEY`, so if that changes, people turn them on again.
- The browser makers' push services (Google, Apple, Mozilla, Microsoft) deliver the notifications. They can't read them, but they see the address in `APP_URL`.
- Other people who forget theirs get a link from an admin, on the People page.

## Installing from another computer

Instead of steps 3 and 4, `./deploy/deploy.sh user@nas-address` does everything over SSH, and running it again updates
the app. It reads the settings from `.env.production` in the project folder. Set `NAS_PORT` for another SSH port, and
`NAS_DIR` for another folder than `/volume1/docker/print-jobs`.
