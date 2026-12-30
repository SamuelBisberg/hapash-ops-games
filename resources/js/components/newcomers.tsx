/** Tells those at a Match who else is in the Room, and whether they play the next one. */
export function Newcomers({
    players,
}: {
    players: { id: number; nickname: string; plays: boolean; waits: boolean }[];
}) {
    const waiting = players.filter((player) => player.waits);

    if (waiting.length === 0) {
        return null;
    }

    return (
        <div role="status" className="flex flex-col gap-1 text-center text-sm text-muted-foreground">
            {[
                { label: 'Joining the next Match', listed: waiting.filter((player) => player.plays) },
                { label: 'Sitting out', listed: waiting.filter((player) => !player.plays) },
            ]
                .filter(({ listed }) => listed.length > 0)
                .map(({ label, listed }) => (
                    <p key={label}>
                        {label}:{' '}
                        {listed.map((player, i) => (
                            <span key={player.id}>
                                {i > 0 && ', '}
                                <bdi>{player.nickname}</bdi>
                            </span>
                        ))}
                    </p>
                ))}
        </div>
    );
}
