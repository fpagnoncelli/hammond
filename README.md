<p align="center">
  <h1 align="center" style="margin-bottom:0">Hammond</h1>

  <p align="center">
    Self-hosted vehicle manager: fuel, expenses, reminders and running costs.
    <br />
    <a href="https://github.com/fpagnoncelli/hammond"><strong>Explore the docs »</strong></a>
    <br />
    <br />
    <a href="https://github.com/fpagnoncelli/hammond/issues">Report Bug</a>
    ·
    <a href="https://github.com/fpagnoncelli/hammond/issues">Request Feature</a>
        ·
    <a href="Screenshots.md">Screenshots</a>
  </p>
</p>

<!-- TABLE OF CONTENTS -->

## Table of Contents

- [About the Project](#about-the-project)
  - [Motivation](#motivation)
  - [Built With](#built-with)
  - [Features](#features)
- [Installation](#installation)
- [Contributing](#contributing)
- [License](#license)
- [Roadmap](#roadmap)
- [Contact](#contact)

<!-- ABOUT THE PROJECT -->

## About The Project

Hammond is a self hosted vehicle management system to track fuel and other 
expenses related to all of your vehicles. 
It supports multiple users sharing multiple vehicles. 
It is the logical successor to Clarkson which has not been updated for quite some time now. 
This repo is a maintained fork of [AlfHou/hammond](https://github.com/AlfHou/hammond), itself a fork of akhilrex's great [project](https://github.com/akhilrex/hammond).

### Motivation and Developer Notes

Both upstream projects ([akhilrex/hammond](https://github.com/akhilrex/hammond) and
[AlfHou/hammond](https://github.com/AlfHou/hammond)) are no longer active. This fork keeps
Hammond working: security fixes, dependency updates and small improvements.

We are trying our best to update with new features and feedback is very welcome.

The project is written using Go for the backend and Vuejs for the front end. 

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/home-dark.png">
  <img alt="Home page" src="images/home-light.png">
</picture>

[More screenshots](Screenshots.md)

### Use of AI

Most of the changes made in this fork, code, tests, translations and documentation, were written with an AI assistant (Claude), under the direction of the maintainer. The original code by akhilrex, AlfHou and their contributors predates this.

The maintainer decides what goes in and approves every release. Every change goes through automated tests, and dependencies are checked for known vulnerabilities every week. If you find a mistake, please [open an issue](https://github.com/fpagnoncelli/hammond/issues).

### Built With

- [Go](https://golang.org/)
- [Go-Gin](https://github.com/gin-gonic/gin)
- [GORM](https://github.com/go-gorm/gorm)
- [SQLite](https://www.sqlite.org/index.html)
- [Vue 3](https://vuejs.org/) with [Vite](https://vite.dev/)
- [Pinia](https://pinia.vuejs.org/)
- [Oruga](https://oruga-ui.com/) with its [Bulma](https://bulma.io/) theme

### Features

- Fillups and expenses for all your vehicles, shared between users who can change everything, only fillups, or nothing; a log of who changed what
- Fuel consumption of each fillup and on average, also with two fuels (petrol and LPG, plug-in hybrids)
- Costs by year and by category, the cost per kilometre or mile, the total cost of ownership, and charts of spending and fuel prices
- Expense categories next to free text, a maintenance history, and a printable vehicle sheet (or PDF)
- Electric and plug-in hybrid vehicles (charges at home or public chargers), and machines counted in engine hours
- Tank capacity and the range of a full tank; odometer readings without a fillup
- Reminders by date or distance (road tax, insurance, servicing), with [notifications](#notifications) on your devices, by email, ntfy or webhook
- Recurring expenses, recorded by themselves on the due date (loan, insurance)
- Installable on phones, with [offline use](#mobile-app-and-offline-use)
- Quick entries: take a photo of a receipt or pump screen, or share it to the app, and fill in the details later
- Filling stations with the last price paid, and discounts
- Attachments on vehicles, fillups and expenses; vehicle documents with an expiry date become reminders
- Search and filters for fillups and expenses
- Two-step login with an authenticator app, and password reset by email
- [Single sign-on](#single-sign-on-openid-connect) with any OpenID Connect provider
- [API keys](#api-keys-and-calendar) for Home Assistant and other programs, and a calendar feed of the reminders
- Scheduled [backups](#backups), with download and restore from the UI
- Import from LubeLogger, May, Clarkson, Fuelly, Drivvo and generic CSV files, export to CSV
- Light and dark theme, ten languages

## Installation

The easiest way to run Hammond is to run it as a docker container.

### Using Docker

Simple setup without mounted volumes (for testing and evaluation)

```sh
  docker run -d -p 3000:3000 --name=hammond ghcr.io/fpagnoncelli/hammond
```

Binding local volumes to the container

```sh
   docker run -d -p 3000:3000 --name=hammond -v "/host/path/to/assets:/assets" -v "/host/path/to/config:/config"  ghcr.io/fpagnoncelli/hammond
```

### Using Docker-Compose

Modify the docker compose file provided [here](https://github.com/fpagnoncelli/hammond/blob/master/docker-compose.yml) 
to update the volume and port binding and run the following command

```yaml
version: '2.1'
services:
  hammond:
    image: ghcr.io/fpagnoncelli/hammond
    container_name: hammond
    volumes:
      - /path/to/config:/config
      - /path/to/data:/assets
    ports:
      - 3000:3000
    restart: unless-stopped
```

```sh
   docker-compose up -d
```

### Switching from akhilrex/hammond or AlfHou/hammond

Your data works as it is. Back up the `/config` and `/assets` folders, then replace the image
(`akhilrex/hammond` or `alfhou/hammond`) with `ghcr.io/fpagnoncelli/hammond` and keep the same
volumes. The database is updated on first start. Going back to the old image is not supported.

If `JWT_SECRET` was left at an old example value, Hammond replaces it, so everyone has to log in again.

### Build from Source / Ubuntu Installation

Although personally I feel that using the docker container is the best way of using 
and enjoying something like hammond, a lot of people in the community are still not 
comfortable with using Docker and wanted to host it natively on their Linux servers.
Follow the link below to get a guide on how to build hammond from source.

[Build from source / Ubuntu Guide](docs/ubuntu-install.md)

### Install on Kubernetes

Manifests for a single-replica deployment are in [`deploy/kubernetes`](deploy/kubernetes):

```sh
kubectl create namespace hammond
kubectl apply -k deploy/kubernetes -n hammond
```

Edit `deploy/kubernetes/ingress.yaml` (host, TLS) first. For SSO or a fixed `JWT_SECRET`, create the optional `hammond` Secret from `secret.example.yaml`.

What they set up:
- **One replica, `Recreate` strategy.** Hammond keeps its data in SQLite, so only one pod may open the database at a time. Running several replicas would need PostgreSQL and shared file storage, which Hammond does not support yet.
- Two `ReadWriteOnce` volumes: `/config` (database, generated JWT secret) and `/assets` (attachments, photos).
- Runs as UID 1000 with a read-only root filesystem, no capabilities and the `RuntimeDefault` seccomp profile.
- Probes: `/api/health/live` (process up, no database access) and `/api/health/ready` (database reachable).
- Hammond stops cleanly on `SIGTERM`, finishing requests in progress.
- `DISABLE_BACKUPS=true`: back up the volumes with your cluster tooling (Velero, volume snapshots, …). Admins can still make and restore backups by hand.

The Docker image still runs as root by default, so existing installations keep working with volumes owned by root. To run it as non-root with Docker, give the user group 0 or make sure it owns the volumes, e.g. `docker run --user 1000:0 …`.

### Mobile app and offline use

Hammond is a Progressive Web App: open it in the browser and choose *Install app* or *Add to Home Screen*.

**It also works without a connection**, for example at a petrol station with no signal:

- The app opens and shows the last data loaded on that device.
- New fillups and expenses are saved on the device and sent automatically when the connection is back. A banner shows how many are waiting.
- Editing, deleting, photos and attachments still need a connection.

Both installing and opening offline **require HTTPS**, e.g. through a reverse proxy. After installing, open the app once more while online, so that it has everything it needs.

The data kept for offline use is removed from the device at logout. Entries not sent yet are kept until the same user logs in again.

### Environment Variables

| Name | Description                                                                                                                | Default |
| ---- | -------------------------------------------------------------------------------------------------------------------------- | ------- |
| JWT_SECRET | The secret used to sign login tokens. If it is not set (or still set to one of the old example values), Hammond generates a random secret on first start and keeps it in `/config/jwt_secret`. | (generated) |
| BACKUP_DIR | Where [backups](#backups) are saved. | `/config/backups` |
| BACKUP_INTERVAL_HOURS | Hours between automatic backups. | 48 |
| BACKUP_KEEP | How many automatic and manual backups to keep. | 5 |
| DISABLE_BACKUPS | Set to `true` to turn off automatic backups, e.g. when the volumes are backed up by other means. | false |
| NTFY_URL, SMTP_HOST, NOTIFY_WEBHOOK_URL, … | See [notifications](#notifications). | (empty: off) |
| APP_URL | The address users open Hammond at, e.g. `https://hammond.example.com`. With the email settings, it turns on "Forgot the password?" on the login page. | (empty: off) |
| TZ | Time zone, e.g. `Europe/Rome`. | UTC |
| PORT | Change the internal port of the application. If you change this you might have to change your docker configuration as well | (empty) |

### Notifications

Hammond can tell you when a reminder is due soon and when it is overdue. Each user turns notifications on in **Settings**.

**On the phone or computer** there is nothing to configure: open Hammond on each device and turn them on there. They arrive even when the app is closed. The browser needs HTTPS, the server needs to reach the Internet, and on iPhone and iPad the app must be on the Home Screen. Notifications go through the push service of the browser (Google, Mozilla, Apple or Microsoft), encrypted so that it cannot read them.

**Other ways** need one or more of these variables:

| Name | Description | Default |
| ---- | ----------- | ------- |
| NTFY_URL | [ntfy](https://ntfy.sh) server, e.g. `https://ntfy.sh` or your own | (empty) |
| NTFY_TOKEN | Access token, if the server wants one | (empty) |
| SMTP_HOST, SMTP_PORT | Mail server. Port 465 uses TLS, the others STARTTLS when available. | (empty), 587 |
| SMTP_USERNAME, SMTP_PASSWORD | Login for the mail server, if it wants one | (empty) |
| SMTP_FROM | Sender, e.g. `Hammond <hammond@example.com>` | (empty) |
| NOTIFY_WEBHOOK_URL | Receives a JSON `POST` with the reminders of all vehicles, e.g. for Home Assistant | (empty) |

Notifications are sent from 8 in the morning, in the time zone of `TZ`. What cannot be sent is tried again every hour.

### API keys and calendar

Under *Settings → API keys* every user can create keys for other programs. A key acts as its
user, on the vehicles that user can see:

- **read only**: for dashboards, scripts and calendars;
- **read and write**: also adds and changes fillups, expenses, reminders and quick entries.

A key can never manage users, backups or settings, delete vehicles or change its user's login.
Send it as `Authorization: Bearer hmd_...`. The calls are described in `/api/openapi.yaml`, and
changes to them are announced in the release notes. Keys work for users who log in with single
sign-on too.

When a key is created, Hammond also shows a **calendar address** with the dated reminders of
your vehicles, to add to any calendar app. Anyone with the address can see them, but do nothing
else: delete the key to stop it. The addresses of older versions still work, but contain the key
itself: replace them.

For example, the number of reminders to deal with in Home Assistant:

```yaml
rest:
  - resource: https://hammond.example.com/api/me/reminders
    headers:
      Authorization: Bearer hmd_...
    scan_interval: 3600
    sensor:
      - name: Hammond reminders
        value_template: "{{ value_json | selectattr('status', 'in', ['soon', 'overdue']) | list | count }}"
```

### Backups

Hammond regularly saves the database and the attachments in a `.tar.gz` file. Admins can make, download, upload, restore and delete backups in **Admin → Backups**.

By default backups are in `/config/backups`, next to the data: they help against mistakes, not against a broken disk. Better keep them on another disk or a NAS:

```yaml
    environment:
      - BACKUP_DIR=/backups
    volumes:
      - /path/to/config:/config
      - /path/to/data:/assets
      - /path/on/another/disk:/backups
```

Restoring replaces all the data, users included. The current data is saved in a new backup first, so a restore can be undone. To move to a new installation, set it up with any admin user, then upload and restore the backup.

A backup contains everything, password hashes included: keep it safe. The generated `JWT_SECRET` is not in it.

### Single sign-on (OpenID Connect)

Hammond can log users in through any OpenID Connect provider (Keycloak, Authentik, Authelia, …). It is off unless `OIDC_ISSUER` and `OIDC_CLIENT_ID` are set.

| Name | Description | Default |
| ---- | ----------- | ------- |
| OIDC_ISSUER | Issuer URL, e.g. `https://sso.example.com/realms/home` for Keycloak. Must be reachable from the Hammond container and from users' browsers under the same URL. | (empty: SSO off) |
| OIDC_CLIENT_ID | Client ID registered at the provider | (empty) |
| OIDC_CLIENT_SECRET | Client secret (confidential client) | (empty) |
| OIDC_PROVIDER_NAME | Shown on the login button ("Log in with …") | SSO |
| OIDC_REDIRECT_URL | Callback URL. Set it when Hammond is behind a reverse proxy that does not send `X-Forwarded-Proto`/`X-Forwarded-Host`. | `<scheme>://<host>/api/auth/oidc/callback` |
| OIDC_SCOPES | Scopes, space separated (`openid` is always added). Replaces the default, e.g. `profile email groups` | `profile email` |
| OIDC_AUTO_REGISTER | Create a Hammond user (role USER) on first login when no user has that email | false |
| OIDC_REQUIRE_VERIFIED_EMAIL | Only match or create users whose email is verified at the provider | true |
| OIDC_DISABLE_PASSWORD_LOGIN | Hide the password form and reject password logins | false |
| OIDC_ADMIN_ROLE | Role or group that makes a user admin; linked users without it become normal users | (empty: roles are set in Hammond) |
| OIDC_ROLE_CLAIM | Claim with the roles or groups, a name or a path such as `resource_access.hammond.roles` | `groups` |

How users are matched: the first time someone logs in, Hammond looks for a user with the same email and links it to the provider account (`iss` + `sub`). From then on that link is used, so changing the email at the provider does not lock anyone out, and a different provider account with the same email cannot take the user over.

Name, email and password of a linked user belong to the provider:

- name and email are copied at each login and cannot be edited in Hammond;
- the Hammond password no longer works. If the provider is unavailable, unset `OIDC_ISSUER` and restart to log in with the old passwords;
- with `OIDC_ADMIN_ROLE`, the role is updated at each login too. The last admin keeps the role, so a wrong value does not lock you out;
- disabling and deletion stay in Hammond. An admin can unlink a user from **Users → Edit**.

Claims missing from the ID token are read from the provider's userinfo endpoint.

Users can be added without a password when they will log in through the provider. Hammond still runs its own first-run setup: create the admin there with the same email as your provider account.

Tested with Keycloak, Authelia and Dex. With any provider:

- create a confidential client with the authorization code flow, and the callback URL above as redirect URI;
- `OIDC_ISSUER` must be exactly the `issuer` shown at `<issuer>/.well-known/openid-configuration`, final slash included;
- ID tokens must be signed with an asymmetric key such as RS256 (in Authentik, select a signing key for the provider);
- if the provider does not say whether emails are verified, set `OIDC_REQUIRE_VERIFIED_EMAIL=false`, but only if users cannot choose their own email there;
- to use groups for `OIDC_ADMIN_ROLE`, many providers want `groups` among the scopes.

#### Keycloak

1. In your realm, **Clients → Create client**: type *OpenID Connect*, a client ID (e.g. `hammond`), **Client authentication: On**, flow **Standard flow** only.
2. **Valid redirect URIs**: `https://hammond.example.com/api/auth/oidc/callback`. **Web origins**: `https://hammond.example.com`.
3. Copy the secret from the **Credentials** tab.
4. Make sure your users have **Email verified** on (or set `OIDC_REQUIRE_VERIFIED_EMAIL=false` if you trust every email in the realm).

To manage roles in Keycloak (optional):

1. In the client, **Roles → Create role**, e.g. `admin`, and assign it to the admins.
2. **Client scopes → hammond-dedicated → Add mapper → By configuration → User Client Role**: client ID `hammond`, token claim name `roles`, **Multivalued** and **Add to ID token** on.
3. Set `OIDC_ADMIN_ROLE=admin` and `OIDC_ROLE_CLAIM=roles`.

```yaml
    environment:
      - OIDC_ISSUER=https://sso.example.com/realms/home
      - OIDC_CLIENT_ID=hammond
      - OIDC_CLIENT_SECRET=<secret from Keycloak>
      - OIDC_PROVIDER_NAME=Keycloak
```

### Setup

When you open Hammond for the first time after a fresh install, you will be presented with the option to either import data from an existing Clarkson instance or setup a fresh instance.

#### Migration from Clarkson

You will have to ensure that the Clarkson database is accessible from the Hammond deployment. In case it is not directly possible, you can always take a backup of the Clarkson database and host it somewhere accessible to Hammond using a temporary container. If the access problem is sorted, you will have to enter the connection string the Clarkson database in the following format.

```
        user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
```

You can check the connectivity from the screen as well.

Note: every user migrated from Clarkson gets a new password, shown once at the end of the migration.

#### Fresh setup

You will have to provide your name, email and password so that an admin user can be created for you.

Once done you will be taken to the login page.

Go through the settings page once and change relevant settings before you start adding vehicles and expenses.

## Contributing

Pull requests are limited to collaborators. For bugs and ideas, please [open an issue](https://github.com/fpagnoncelli/hammond/issues).

### Dev Setup

If you want to contribute to the project you need to set it up
for development first.

Fork and clone the project. Once you have it on your own machine,
open up a terminal and navigate to the `server/` directory.

In the `server/` directory run the command `go run main.go`.
After some initial
setup, the server should be listening on at port `3000`.

Next, open a new terminal. Navigate to the `ui/` directory and run `npm install`
(Node.js 22.12 or newer). This will install all the dependencies for the frontend.
After the command is done running, run `npm run dev`. After some output, the
frontend should be accessible at `http://localhost:5173`; it forwards `/api` to
the server on port 3000 (set `API_BASE_URL` to use another one).
`npm test` runs the unit tests and `npm run lint` the linter.
`npm run test:browser` tries the main screens in a real browser: it needs Go and,
the first time, `npx playwright install chromium`.

You should be greeted with a setup wizard the first time you run the project.

Now, simply follow the instructions in order to set up your fresh install.

## License

Distributed under the AGPL-3.0 License. See `LICENSE` for more information.

## Roadmap

The plans for the next versions are in the [roadmap issue](https://github.com/fpagnoncelli/hammond/issues/46): comments and ideas are welcome.

<!-- CONTACT -->

## Contact

Project Link: [https://github.com/fpagnoncelli/hammond](https://github.com/fpagnoncelli/hammond)

