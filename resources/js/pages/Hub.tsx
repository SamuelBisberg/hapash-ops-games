import { GameCard } from '@/components/game-card';
import { HubFilters } from '@/components/hub-filters';
import { LiveNow } from '@/components/live-now';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { useLiveNowShown } from '@/hooks/use-live-now';
import AppLayout from '@/layouts/app-layout';
import { askHub, isNarrowed, unfiltered } from '@/lib/hub-query';
import type { HubGame, HubQuery } from '@/types/games';
import type { LiveMatch } from '@/types/live';

interface Props {
    games: HubGame[];
    query: HubQuery;
    /** The IDs of this Player's Favorites. */
    favorites: string[];
    live: LiveMatch[];
}

export default function Hub({ games, query, favorites, live }: Props) {
    const showLive = useLiveNowShown();
    const narrowed = isNarrowed(query);
    // A heart emptied here or in Settings doesn't ask for the Games again, so its card is left out here.
    const shown = query.favorites ? games.filter((game) => favorites.includes(game.id)) : games;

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
                <ul aria-label="Games" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {shown.map((game) => (
                        <li key={game.id} className="grid">
                            <GameCard game={game} favorite={favorites.includes(game.id)} />
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

Hub.layout = AppLayout;
