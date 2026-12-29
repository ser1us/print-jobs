# Print Jobs

A small web app for running a 3D printing queue for friends and family. Customers log in with Google, upload a 3MF or
STL file or paste a link, see it in 3D, pick a filament from [Spoolman](https://github.com/Donkie/Spoolman) and get a
rough material price. The owner approves prints on a board and sets the final price, which is paid by TWINT or Swiss
QR-bill. In English and German.

Built with [Laravel for Go](https://laravel.com/go), React and SQLite.

## Development

    cp .env.example .env
    laravel key:generate
    laravel migrate
    laravel dev

All settings are in `.env`, which is never committed. With `APP_ENV=local` you can log in without Google.

## Running it

Every push to `main` publishes an image for amd64 and arm64. [deploy/README.md](deploy/README.md) explains how to run
it with Docker Compose and a public address.
