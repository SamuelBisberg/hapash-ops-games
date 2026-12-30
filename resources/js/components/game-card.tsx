import { CreateRoomButton } from '@/components/create-room-button';
import { Badge } from '@/components/ui/badge';
import {
    Card,
    CardAction,
    CardContent,
    CardDescription,
    CardFooter,
    CardHeader,
    CardTitle,
} from '@/components/ui/card';
import type { Game } from '@/types/games';

export function GameCard({ game }: { game: Game }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>{game.name}</CardTitle>
                {game.minutes > 0 && <CardDescription>{game.minutes} min</CardDescription>}
                {!game.playable && (
                    <CardAction>
                        <Badge variant="outline">Coming soon</Badge>
                    </CardAction>
                )}
            </CardHeader>
            <CardContent className="mt-auto">
                <Badge variant="secondary">{playerCount(game)}</Badge>
            </CardContent>
            {game.playable && game.section === 'multiplayer' && (
                <CardFooter>
                    <CreateRoomButton game={game} />
                </CardFooter>
            )}
        </Card>
    );
}

function playerCount({ min_players: min, max_players: max }: Game) {
    if (min !== max) {
        return `${min}–${max} players`;
    }

    return max === 1 ? '1 player' : `${max} players`;
}
