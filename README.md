<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## Avatars

Every Player has an Avatar. The pictures to choose from are rows that a seeder adds, and it stores each file with [Media Library](https://spatie.be/docs/laravel-medialibrary-go/v1/introduction) on the `public` disk, served from `/storage`. Run it once after migrating, and again on each release that adds pictures (with `--force` in production):

```shell
laravel db:seed avatars
```

The originals are in `support/avatars/pictures`, built into the binary, and `CREDITS.md` there says where each came from. To keep them in S3 instead, set `MEDIA_DISK`. No conversions are made, so ImageMagick and a queue worker aren't needed.

## Games

The Hub's cards are rows of the `games` table. A seeder adds the Games that are in code, each with its picture from `support/games/pictures`, and on a later run overwrites only what code owns (type, numbers of Players, whether sockets are needed and whether it is playable), so edited names, descriptions, lengths and pictures stay. It also fills in the length of a Game that had none. Run it once after migrating, and again on each release (with `--force` in production):

```shell
laravel db:seed games
```

Rows added by hand show as cards too, and the seeder leaves them alone.

## Live updates over sockets

`LIVE_UPDATES` in `.env` chooses how Rooms and the Hub hear of changes:

| Value | What runs | How many socket servers |
| --- | --- | --- |
| `polling` (default) | nothing extra: browsers ask every few seconds | none |
| `reverb` | this app's own [Reverb](https://laravel.com/go/docs/websockets) server | exactly one |
| `sockudo` | [Sockudo](https://github.com/sockudo/sockudo), with Redis | as many as you need |

No third-party service is involved, and why is in [ADR 0002](docs/adr/0002-live-updates-by-polling-or-our-own-socket-server.md). Browsers learn from the app which server to use, so one build works whatever you choose, and a browser that can't connect goes on polling. `BROADCAST_CONNECTION` doesn't matter here, and no queue worker is needed for the updates.

### Reverb on your machine

Set these in `.env`, with any made-up credentials, and restart the app:

```ini
LIVE_UPDATES=reverb
REVERB_APP_ID=local
REVERB_APP_KEY=local-key
REVERB_APP_SECRET=local-secret
```

Then start the socket server in a second terminal, next to `bun run dev`:

```shell
bun run dev:sockets
```

### Sockudo on your machine

Set these in `.env`, start Sockudo and Redis, and restart the app:

```ini
LIVE_UPDATES=sockudo
SOCKUDO_APP_ID=local
SOCKUDO_APP_KEY=local-key
SOCKUDO_APP_SECRET=local-secret
```

```shell
docker compose --profile sockudo up -d
```

In production, run as many Sockudo servers as you need against one Redis, behind a load balancer, with client events off (`SOCKUDO_DEFAULT_APP_ENABLE_CLIENT_MESSAGES=false`). `SOCKUDO_HOST`, `SOCKUDO_PORT` and `SOCKUDO_SCHEME` are where the app and the browsers reach them. `compose.yaml` is for development only.

### Reverb on the server

The socket server is the app's binary run with another command, as a second long-running process. Run it on the same machine, from the directory that has the `.env` file, under whatever keeps the app running (such as systemd), and restart it with each release:

```shell
./app reverb:start
```

It keeps connections in memory, so run exactly one. Restarting it loses nothing: browsers poll until they are connected again. It has not been load-tested.

Pages served over HTTPS may only connect over TLS. The simplest way is to let the reverse proxy that serves the app also pass the paths under `/app` (browsers' WebSockets) and `/apps` (the app's updates) to the socket server, which then listens to the proxy alone:

```ini
LIVE_UPDATES=reverb
REVERB_APP_ID=a-random-id
REVERB_APP_KEY=a-random-key
REVERB_APP_SECRET=a-long-random-secret
REVERB_HOST=games.example.com
REVERB_PORT=443
REVERB_SCHEME=https
REVERB_SERVER_HOST=127.0.0.1
REVERB_SERVER_PORT=8080
REVERB_APP_ALLOWED_ORIGINS=games.example.com
```

With nginx, for example:

```nginx
location ~ ^/apps?/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "Upgrade";
    proxy_read_timeout 120s;
}
```

Without a proxy, give the socket server a certificate with `REVERB_SERVER_TLS_CERT` and `REVERB_SERVER_TLS_KEY`, and set `REVERB_HOST`, `REVERB_PORT` and `REVERB_SCHEME=https` to where browsers reach it.

If an update can't be sent, the Player's action still succeeds and the failure is logged.

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Contributing

We welcome bug reports and feature ideas as [issues](https://github.com/laravel/go/issues). This repository doesn't accept pull requests from outside contributors. Instead, once the Laravel team approves an issue, an agent makes the change and opens the pull request. To learn what makes a good issue and what happens after you open one, check out the [contribution guide](CONTRIBUTING.md).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

Please review [our security policy](https://github.com/laravel/go/security/policy) on how to report security vulnerabilities.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
