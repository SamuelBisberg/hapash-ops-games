<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## Live updates over sockets

Screens update by polling, which needs nothing extra. With sockets on, Rooms and the Hub change as soon as someone acts, served by this app's own [Reverb](https://laravel.com/go/docs/websockets) server. No third-party service is involved, and why is in [ADR 0002](docs/adr/0002-live-updates-by-polling-or-our-own-socket-server.md). Browsers learn from the app whether sockets are on, so one build works either way, and a browser that can't connect goes on polling.

### On your machine

Set these in `.env`, with any made-up credentials, and restart the app:

```ini
SOCKETS_ENABLED=true
REVERB_APP_ID=local
REVERB_APP_KEY=local-key
REVERB_APP_SECRET=local-secret
```

Then start the socket server in a second terminal, next to `bun run dev`:

```shell
bun run dev:sockets
```

`BROADCAST_CONNECTION` doesn't matter here, and no queue worker is needed for the updates.

### On the server

The socket server is the app's binary run with another command, as a second long-running process. Run it on the same machine, from the directory that has the `.env` file, under whatever keeps the app running (such as systemd), and restart it with each release:

```shell
./app reverb:start
```

It keeps connections in memory, so run exactly one. Restarting it loses nothing: browsers poll until they are connected again. It has not been load-tested.

Pages served over HTTPS may only connect over TLS. The simplest way is to let the reverse proxy that serves the app also pass the paths under `/app` (browsers' WebSockets) and `/apps` (the app's updates) to the socket server, which then listens to the proxy alone:

```ini
SOCKETS_ENABLED=true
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
