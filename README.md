# Print Jobs

A self-hosted web app for everyone whose friends and family keep asking "can you print this for me?". They upload a
model, pick a filament and see what the material costs. You approve it, set the price and work through a board.

## Why this exists

I have 3D printers, so everyone I know has something for me to print. I got fed up with all the requests: a link here,
a file there, "in blue, please", and nobody knowing what it costs or when it's done. Now I send people one link. They
upload their model, pick a colour and see the material cost, and I have a single board that shows what to print next
and who still has to pay.

## Features

**Ordering**

- Upload a 3MF or STL file, or paste a link to a model. Printables links also show the name and photo.
- See the model in 3D, in the colours of the chosen filaments.
- Just pick a colour, also one from an earlier print, and leave the material to you, or choose the exact filament in the advanced mode.
- Pick from the filaments that are really there, straight from [Spoolman](https://github.com/Donkie/Spoolman), with up
  to four for a multicolour model.
- Set the filament you really print with, also one that isn't in Spoolman. Customers see it next to what they asked for.
- Get a rough price for filament and electricity right away. Your work and time are added on top.
- Pick the print up or have it sent, with saved delivery and billing addresses.
- Say by when you need it, and ask for a quote: nothing is printed until you accept the price.
- Order an earlier print again.
- See how many prints come first.

**Running the queue**

- A board with drag and drop, from review to picked up or sent.
- The final price is yours to set, and customers see it before anything is printed.
- Delivery fees by weight, and Swiss Post tracking for prints that are sent.
- See if there is enough filament for everything in the queue, with a link to search for more in a shop.
- A printer is suggested by size and number of colours. Add your own printers on the Printers page.
- Search all prints by title, person, filament, notes or number.
- Statistics for each year: income, orders, filament, customers and printers.
- Comments on each print, so questions don't get lost in a chat, and a list of the ones you haven't read.

**Getting paid**

- Customers see how to pay once their print is done.
- TWINT, with the amount and message to use.
- A Swiss QR-bill with everything filled in, to scan with a banking app.
- See who still owes you for finished prints, and send a reminder.
- Prints stay on the board until you confirm the payment, and then move to the paid ones of that year.

**People and notifications**

- Accounts with a password or passkey. New people wait for your approval, or need an invite link.
- Other admins can help with the queue.
- Notifications in the browser, even when the page is closed, and on your phone through Home Assistant.
- English and German, on computers and phones.

## What to know first

- Prices are in Swiss francs, and the payment options are made for Switzerland.
- It needs a running Spoolman for the list of filaments.
- It doesn't slice models or control printers. You still do that in your slicer.

## Running it with Docker Compose

The image works on amd64 and arm64, so also on a NAS with an ARM chip. Put these two files in one folder, for example
`/volume1/docker/print-jobs`.

`compose.yaml`, which needs no changes:

```yaml
# Runs Print Jobs with its own public https address. The settings are in the .env file next to this one.
name: print-jobs

x-app: &app
    image: ghcr.io/ser1us/print-jobs:latest # for amd64 and arm64
    env_file: .env
    environment:
        APP_ENV: production
        APP_DEBUG: 'false'
        SERVER_HOST: 0.0.0.0
        SERVER_PORT: '8000'
        LOG_CHANNEL: stderr
        DATABASE_URL: sqlite:storage/database.sqlite
        SESSION_DRIVER: database
        CACHE_STORE: database
        QUEUE_CONNECTION: database
        FILESYSTEM_DISK: local
    volumes:
        - ./data:/app/storage
    read_only: true
    tmpfs:
        - /tmp
    # Starts as root to give the data folder to the app's user, and then continues as that user.
    user: root
    cap_drop: [ALL]
    cap_add: [CHOWN, DAC_OVERRIDE, SETUID, SETGID]
    security_opt: ['no-new-privileges:true']
    logging: &logging
        driver: json-file
        options: { max-size: 10m, max-file: '3' }

services:
    # Brings the database up to date when it starts, and prints a link while the owner has no password.
    app:
        <<: *app
        restart: unless-stopped
        stop_grace_period: 30s
        healthcheck:
            test: ['CMD', 'wget', '-q', '-O', '/dev/null', 'http://127.0.0.1:8000/up']
            interval: 10s
            timeout: 5s
            retries: 6
            start_period: 2m

    worker:
        <<: *app
        command: ['queue:work']
        restart: unless-stopped
        stop_grace_period: 30s

    # Gives the app its public https address. No port is opened on the NAS or the router.
    tailscale:
        image: docker.io/tailscale/tailscale:stable
        hostname: print-jobs
        environment:
            TS_AUTHKEY: ${TS_AUTHKEY:-}
            TS_AUTH_ONCE: 'true'
            TS_STATE_DIR: /var/lib/tailscale
            TS_SERVE_CONFIG: /config/funnel.json
            FUNNEL: >-
                {"TCP": {"443": {"HTTPS": true}},
                "Web": {"$${TS_CERT_DOMAIN}:443": {"Handlers": {"/": {"Proxy": "http://app:8000"}}}},
                "AllowFunnel": {"$${TS_CERT_DOMAIN}:443": true}}
        entrypoint: ['/bin/sh', '-ec']
        command:
            ['mkdir -p /config && printf "%s" "$$FUNNEL" > /config/funnel.json && exec /usr/local/bin/containerboot']
        volumes:
            - ./tailscale-state:/var/lib/tailscale
        restart: unless-stopped
        depends_on:
            app: { condition: service_healthy }
        logging: *logging
```

`.env`, with your own settings:

```ini
APP_NAME="Print Jobs"
# Create it once and keep it:  docker run --rm ghcr.io/ser1us/print-jobs:latest key:generate --show
APP_KEY=
# "print-jobs" followed by the name of your tailnet, from the DNS page of the Tailscale console.
APP_URL=https://print-jobs.example.ts.net
# From https://login.tailscale.com/admin/settings/keys, only used for the first start.
TS_AUTHKEY=

# The owner's email address, or several with commas in between.
ADMIN_EMAILS=
# With true, only people with an invite link can create an account.
INVITE_ONLY=false
# The address of Spoolman, as the NAS reaches it. If it runs on the NAS too, use the address of the NAS, not localhost.
SPOOLMAN_URL=http://192.168.1.10:7912

TWINT_PHONE=
# For a Swiss QR-bill. Leave the IBAN empty for TWINT only.
PAYMENT_IBAN=
PAYMENT_NAME=
PAYMENT_STREET=
PAYMENT_HOUSE_NUMBER=
PAYMENT_ZIP=
PAYMENT_CITY=

ELECTRICITY_CHF_PER_KWH=0.30
PRINTER_WATTS=100
PRINT_GRAMS_PER_HOUR=20
DEFAULT_FILAMENT_CHF_PER_KG=15

# The webhook of a Home Assistant automation that notifies you. Leave empty for no notifications.
HOME_ASSISTANT_WEBHOOK_URL=
```

Then start it, and open the link in the log to set the owner's password:

    docker compose up -d
    docker compose logs app

[deploy/README.md](deploy/README.md) explains how to prepare Tailscale for the public address, the steps on a UGREEN
NAS, updates and backups. Both files are also in [deploy](deploy).

## Development

Built with [Laravel for Go](https://laravel.com/go), React and SQLite.

    cp .env.example .env
    laravel key:generate
    laravel migrate
    laravel dev

All settings are in `.env`, which is never committed. With `APP_ENV=local` you can log in without a password.

## Ideas and contributions

Got an idea? Open it in the [Discussions](https://github.com/ser1us/print-jobs/discussions). I'm not accepting pull
requests for now, so only the automatic library updates can open them. The code is under the MIT license, so feel free to fork it.

## AI and no guarantee

The initial skeleton of this project was made using AI. It comes as it is, without any guarantee, so use it at your own
risk.
