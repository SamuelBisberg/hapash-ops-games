import { router } from '@inertiajs/react';

import type { HubQuery } from '@/types/games';

/** The search and filters as they are when a Player hasn't asked for anything. */
export const unfiltered: Pick<HubQuery, 'q' | 'type' | 'players_from' | 'players_to' | 'length' | 'favorites'> = {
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

/** Lists the Hub's Games anew, keeping the query in the address. Defaults are left out of it. */
export function askHub(query: HubQuery) {
    const asked = { ...query, q: query.q.trim() };

    router
        // Held before the answer comes, so that a second choice made meanwhile adds to this one.
        .optimistic<{ query: HubQuery }>(() => ({ query: asked }))
        .get('/', Object.fromEntries(Object.entries(asked).filter(([, value]) => Boolean(value))), {
            only: ['games', 'query'],
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
}
