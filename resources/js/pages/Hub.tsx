import { GameCard } from '@/components/game-card';
import { LiveNow } from '@/components/live-now';
import { useLiveNowShown } from '@/hooks/use-live-now';
import AppLayout from '@/layouts/app-layout';
import type { HubGame } from '@/types/games';
import type { LiveMatch } from '@/types/live';

export default function Hub({ games, live }: { games: HubGame[]; live: LiveMatch[] }) {
    const showLive = useLiveNowShown();

    return (
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
            {showLive && <LiveNow matches={live} />}
            <ul aria-label="Games" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {games.map((game) => (
                    <li key={game.id} className="grid">
                        <GameCard game={game} />
                    </li>
                ))}
            </ul>
        </div>
    );
}

Hub.layout = AppLayout;
