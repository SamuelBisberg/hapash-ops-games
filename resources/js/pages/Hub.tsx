import { GameCard } from '@/components/game-card';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';

const sections: { id: Game['section']; title: string }[] = [
    { id: 'single-player', title: 'Single-player' },
    { id: 'multiplayer', title: 'Multiplayer' },
];

export default function Hub({ games }: { games: Game[] }) {
    return (
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-8">
            {sections.map(({ id, title }) => (
                <section key={id} aria-labelledby={id} className="flex flex-col gap-3">
                    <h2 id={id} className="font-heading text-lg font-semibold">
                        {title}
                    </h2>
                    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {games
                            .filter((game) => game.section === id)
                            .map((game) => (
                                <li key={game.id} className="grid">
                                    <GameCard game={game} />
                                </li>
                            ))}
                    </ul>
                </section>
            ))}
        </div>
    );
}

Hub.layout = AppLayout;
