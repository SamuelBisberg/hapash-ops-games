import { GameCard } from '@/components/game-card';
import { LiveNow } from '@/components/live-now';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { useLiveNowShown } from '@/hooks/use-live-now';
import AppLayout from '@/layouts/app-layout';
import { askHub } from '@/lib/hub-query';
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
    const searching = query.q !== '';

    return (
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
            {showLive && <LiveNow matches={live} hidden={searching} />}
            {searching && games.length === 0 ? (
                <Empty className="border">
                    <EmptyHeader>
                        <EmptyTitle>No Games found</EmptyTitle>
                        <EmptyDescription>No Game matches your search.</EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                        <Button variant="outline" onClick={() => askHub({ ...query, q: '' })}>
                            Reset search
                        </Button>
                    </EmptyContent>
                </Empty>
            ) : (
                <ul aria-label="Games" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {games.map((game) => (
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
