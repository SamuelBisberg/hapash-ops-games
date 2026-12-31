import { InfiniteScroll } from '@inertiajs/react';
import { useState } from 'react';

import { GameCard } from '@/components/game-card';
import { HubFilters } from '@/components/hub-filters';
import { LiveNow } from '@/components/live-now';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Spinner } from '@/components/ui/spinner';
import { useLiveNowShown } from '@/hooks/use-live-now';
import AppLayout from '@/layouts/app-layout';
import { askHub, isNarrowed, unfiltered } from '@/lib/hub-query';
import type { HubGames, HubQuery } from '@/types/games';
import type { LiveMatch } from '@/types/live';

interface Props {
    games: HubGames;
    query: HubQuery;
    /** The IDs of this Player's Favorites. */
    favorites: string[];
    live: LiveMatch[];
}

export default function Hub({ games, query, favorites, live }: Props) {
    const showLive = useLiveNowShown();
    const narrowed = isNarrowed(query);
    // InfiniteScroll counts the pages itself, so it is mounted anew when the list is back at its
    // first page: a new search, filter or sort, or a visit that answers with the whole page.
    const [list, setList] = useState({ games, starts: 0 });
    if (games !== list.games) {
        setList({ games, starts: games.current_page === 1 ? list.starts + 1 : list.starts });
    }
    // A heart emptied here or in Settings doesn't ask for the Games again, so its card is left out here.
    const shown = query.favorites ? games.data.filter((game) => favorites.includes(game.id)) : games.data;

    return (
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
            <HubFilters query={query} />
            {showLive && <LiveNow matches={live} hidden={narrowed} />}
            {narrowed && shown.length === 0 ? (
                <Empty className="border">
                    <EmptyHeader>
                        <EmptyTitle>No Games found</EmptyTitle>
                        <EmptyDescription>No Game matches your search and filters.</EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                        <Button variant="outline" onClick={() => askHub({ ...query, ...unfiltered })}>
                            Reset
                        </Button>
                    </EmptyContent>
                </Empty>
            ) : (
                <div>
                    <InfiniteScroll
                        key={list.starts}
                        data="games"
                        as="ul"
                        aria-label="Games"
                        className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
                        buffer={300}
                        // A refresh or a shared link starts from the first page, not the one scrolled to.
                        preserveUrl
                        // Otherwise errors left on the page, as a wrong Room code leaves one, would make the
                        // next page count as refused, and it would be asked for again and again.
                        params={{ preserveErrors: false }}
                        loading={<Spinner className="mx-auto mt-6 size-6" />}
                    >
                        {shown.map((game) => (
                            <li key={game.id} className="grid">
                                <GameCard game={game} favorite={favorites.includes(game.id)} />
                            </li>
                        ))}
                    </InfiniteScroll>
                </div>
            )}
        </div>
    );
}

Hub.layout = AppLayout;
