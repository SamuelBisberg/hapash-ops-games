import { router } from '@inertiajs/react';

import type { HubQuery } from '@/types/games';

/** Lists the Hub's Games anew, keeping the query in the address. */
export function askHub(query: HubQuery) {
    router.get('/', Object.fromEntries(Object.entries(query).filter(([, value]) => value !== '')), {
        only: ['games', 'query'],
        preserveState: true,
        preserveScroll: true,
        replace: true,
    });
}
