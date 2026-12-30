import { type ReloadOptions, router } from '@inertiajs/core';
import { usePage } from '@inertiajs/react';
import { configureEcho, echoIsConfigured, useConnectionStatus, useEchoPublic } from '@laravel/echo-react';
import { useCallback, useEffect, useRef, useState } from 'react';

import type { SocketServer } from '@/types/inertia';

// A connected browser still asks now and then: the server applies what has fallen due only when
// asked, and takes a Player whose browser is silent for 2 minutes to have gone. A browser may slow
// a hidden tab's timers to once a minute.
const checkInEvery = 30_000;

/**
 * Fetches what is on screen again when the server says on the channel that it has changed, and
 * returns a function that does so on demand. With pollEvery, it also asks that often for as long
 * as no socket is connected, as is always so while sockets are off.
 */
export function useUpdates(channel: string, options: ReloadOptions, pollEvery?: number) {
    connect(usePage().props.sockets);

    const { refresh, poll } = useRefresh(options);
    const status = useConnectionStatus();
    const [subscribed, setSubscribed] = useState(false);
    const { channel: subscription } = useEchoPublic(channel, 'Updated', refresh);

    useEffect(() => {
        subscription()?.subscribed(() => {
            setSubscribed(true);
            // Nothing sent before now reached this browser.
            refresh();
        });
    }, [channel, subscription, refresh]);

    const every = pollEvery && (status === 'connected' && subscribed ? checkInEvery : pollEvery);

    useEffect(() => {
        if (!every) {
            return;
        }
        const timer = setInterval(poll, every);

        return () => clearInterval(timer);
    }, [every, poll]);

    return refresh;
}

/**
 * Reloads one at a time, so that an older answer can't undo a newer one. A refresh asked for
 * meanwhile follows, while a poll is dropped.
 */
function useRefresh(initialOptions: ReloadOptions) {
    const [options] = useState(initialOptions);
    const busy = useRef(false);
    const stale = useRef(false);
    const here = useRef(true);

    useEffect(() => {
        here.current = true;

        return () => {
            here.current = false;
        };
    }, []);

    const refresh = useCallback(
        function again() {
            if (!here.current) {
                return;
            }
            if (busy.current) {
                stale.current = true;

                return;
            }
            busy.current = true;
            router.reload({
                preserveErrors: true,
                ...options,
                onFinish: () => {
                    busy.current = false;
                    if (stale.current) {
                        stale.current = false;
                        again();
                    }
                },
            });
        },
        [options],
    );

    const poll = useCallback(() => {
        if (!busy.current) {
            refresh();
        }
    }, [refresh]);

    return { refresh, poll };
}

/** Sets Echo up, once: for our own socket server, or for none while sockets are off. */
function connect(server: SocketServer | null) {
    if (echoIsConfigured()) {
        return;
    }
    if (!server) {
        configureEcho({ broadcaster: 'null' });

        return;
    }
    configureEcho({
        broadcaster: 'reverb',
        key: server.key,
        wsHost: server.host,
        wsPort: server.port,
        wssPort: server.port,
        forceTLS: server.scheme === 'https',
        enabledTransports: ['ws', 'wss'],
        namespace: false,
    });
}
