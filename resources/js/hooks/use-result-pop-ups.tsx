import { useEffect, useRef } from 'react';
import { toast } from 'sonner';

import type { MatchResult } from '@/types/live';

const list = new Intl.ListFormat('en-GB');

/**
 * Returns what to hand the results to each time they are fetched. Each pops up once, except
 * those in the first lot, which ended before the Player got here.
 */
export function useResultPopUps() {
    const seen = useRef<Set<number>>(null);
    const here = useRef(true);

    useEffect(() => {
        here.current = true;

        return () => {
            here.current = false;
            // Sonner would hand those still up to the next Toaster.
            toast.dismiss();
        };
    }, []);

    return (results: MatchResult[]) => {
        // An answer can arrive after Live Now has been switched off.
        if (!here.current) {
            return;
        }

        const first = seen.current === null;
        seen.current ??= new Set();

        for (const result of results) {
            if (!first && !seen.current.has(result.id)) {
                toast(<Announcement {...result} />);
            }
            seen.current.add(result.id);
        }
    };
}

function Announcement({ players, did }: MatchResult) {
    let named = 0;

    return (
        <>
            {/* Each Nickname is kept apart, as it may be written right to left. */}
            {list
                .formatToParts(players)
                .map(({ type, value }) => (type === 'element' ? <bdi key={named++}>{value}</bdi> : value))}{' '}
            {did}
        </>
    );
}
