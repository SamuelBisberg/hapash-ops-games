import type { Page } from '@inertiajs/core';
import { router } from '@inertiajs/react';

import type { HubGames, HubQuery } from '@/types/games';

/** The search and filters as they are when a Player hasn't asked for anything. */
const unfiltered: Pick<HubQuery, 'q' | 'type' | 'players_from' | 'players_to' | 'length' | 'favorites'> = {
    q: '',
    type: '',
    players_from: 0,
    players_to: 0,
    length: 0,
    favorites: false,
};

export function activeFilters({ type, players_from, players_to, length, favorites }: HubQuery) {
    return [type, players_from || players_to, length, favorites].filter(Boolean).length;
}

/** True when a search or a filter narrows the list. */
export function isNarrowed(query: HubQuery) {
    return query.q !== '' || activeFilters(query) > 0;
}

/** Lists the Hub's Games anew from the first page, keeping the query in the address. Defaults are left out of it. */
export function askHub(query: HubQuery) {
    const asked = { ...query, q: query.q.trim() };

    router
        // Held before the answer comes, so that a second choice made meanwhile adds to this one.
        .optimistic<{ query: HubQuery }>(() => ({ query: asked }))
        .get('/', Object.fromEntries(Object.entries(asked).filter(([, value]) => Boolean(value))), {
            only: ['games', 'query'],
            // Without this the new Games would be added after those already loaded.
            reset: ['games'],
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
}

const resetListeners = new Set<() => void>();

/**
 * Tells of every Reset, even one that leaves the query's `q` empty as it was, as when the search
 * typed hasn't been asked for yet. Returns how to stop listening.
 */
export function onHubReset(listener: () => void) {
    resetListeners.add(listener);

    return () => {
        resetListeners.delete(listener);
    };
}

/** Drops the search and the filters. */
export function resetHub(query: HubQuery) {
    resetListeners.forEach((listener) => listener());
    askHub({ ...query, ...unfiltered });
}

/**
 * To call once a Favorite is removed. With "Favorites only" on, the Games after it move up a
 * place, so the next page would pass over one: the last page loaded is fetched again to get it.
 */
export function fillFavoritesGap(page: Page) {
    const { query, games } = page.props as { query?: HubQuery; games?: HubGames };

    if (query?.favorites && games?.next_page_url) {
        router.reload({ only: ['games'], data: { page: games.current_page }, preserveUrl: true });
    }
}
