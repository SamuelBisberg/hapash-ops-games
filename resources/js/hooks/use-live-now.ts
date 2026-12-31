import { useSyncExternalStore } from 'react';

const storageKey = 'live-now';

const listeners = new Set<() => void>();
let shown: boolean | undefined;

/** Whether this browser shows what is being played on the Hub. It does until the Player switches it off. */
export function useLiveNowShown() {
    return useSyncExternalStore(
        subscribe,
        () => (shown ??= storedChoice()),
        () => true,
    );
}

export function setLiveNowShown(value: boolean) {
    shown = value;

    try {
        localStorage.setItem(storageKey, value ? 'on' : 'off');
    } catch {
        // Storage is blocked or full: the choice lasts until the next reload.
    }

    listeners.forEach((listener) => listener());
}

function storedChoice() {
    try {
        return localStorage.getItem(storageKey) !== 'off';
    } catch {
        return true;
    }
}

function subscribe(listener: () => void) {
    listeners.add(listener);

    return () => {
        listeners.delete(listener);
    };
}
