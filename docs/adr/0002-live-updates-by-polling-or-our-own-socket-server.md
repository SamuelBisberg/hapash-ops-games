# Live updates come by polling or from our own socket server

A screen has to change when another Player acts. Infrastructure must be self-hosted or a standard AWS service, so third-party socket services and managed hosting are ruled out. The database holds the whole state, a Player's choice always arrives as an ordinary request, and an update only says that something changed, after which the browser fetches its own view. Game rules therefore don't depend on how updates arrive.

Polling is the default and needs nothing extra. One environment setting, read at startup, switches sockets on, served by the framework's Reverb server (`reverb:start`) from this app's binary, on the same AWS server. A Game can declare that it requires sockets, and is not offered while they are off.

The framework's documentation calls `reverb:start` a local development server and recommends a managed one for production. We run it in production anyway. It is one process that keeps connections in memory and can't be spread across machines, which we expect to be enough for one office. It has not been load-tested.

AWS API Gateway WebSocket APIs would give sockets to a serverless deployment. We leave them out: the framework has no broadcast driver for them, so we would write the server side and the browser side ourselves. A serverless deployment would use polling.

## Consequences

- Restarting the socket server drops connections but loses nothing.
- Browsers can't send choices through the socket. A fast-action Game would need its own game loop and two-way messaging, which this design does not provide.
