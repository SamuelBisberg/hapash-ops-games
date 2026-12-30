import { useSyncExternalStore } from 'react';

export type Appearance = 'light' | 'dark' | 'system';

/** The script in `resources/views/app.html` reads the same key and applies it the same way. */
const storageKey = 'appearance';

const listeners = new Set<() => void>();
let appearance: Appearance = 'system';

/** Call once, at boot. From then on the theme follows the choice, and the operating system while that is "system". */
export function initializeAppearance() {
    // The SSR build runs the app's entry too.
    if (typeof window === 'undefined') {
        return;
    }

    appearance = storedAppearance();
    darkScheme().addEventListener('change', applyAppearance);
    applyAppearance();
}

export function useAppearance() {
    return useSyncExternalStore(
        subscribe,
        () => appearance,
        (): Appearance => 'system',
    );
}

export function setAppearance(value: Appearance) {
    appearance = value;

    try {
        localStorage.setItem(storageKey, value);
    } catch {
        // Storage is blocked or full: the choice lasts until the next reload.
    }

    applyAppearance();
    listeners.forEach((listener) => listener());
}

function storedAppearance(): Appearance {
    try {
        const value = localStorage.getItem(storageKey);

        return value === 'light' || value === 'dark' ? value : 'system';
    } catch {
        return 'system';
    }
}

function applyAppearance() {
    const dark = appearance === 'dark' || (appearance === 'system' && darkScheme().matches);

    document.documentElement.classList.toggle('dark', dark);
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
}

function darkScheme() {
    return window.matchMedia('(prefers-color-scheme: dark)');
}

function subscribe(listener: () => void) {
    listeners.add(listener);

    return () => {
        listeners.delete(listener);
    };
}
