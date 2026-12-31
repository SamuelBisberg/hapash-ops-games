import { Link } from '@inertiajs/react';
import { ClockIcon, Gamepad2Icon, PlayIcon, RadioIcon, UserIcon, UsersIcon } from 'lucide-react';

import { CreateRoomButton } from '@/components/create-room-button';
import { FavoriteToggle } from '@/components/favorite-toggle';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    Card,
    CardAction,
    CardContent,
    CardDescription,
    CardFooter,
    CardHeader,
    CardTitle,
} from '@/components/ui/card';
import type { HubGame } from '@/types/games';

export function GameCard({ game, favorite }: { game: HubGame; favorite: boolean }) {
    return (
        <Card>
            {game.picture_url ? (
                <img src={game.picture_url} alt="" loading="lazy" className="aspect-video w-full object-cover" />
            ) : (
                <div className="-mt-(--card-spacing) flex aspect-video items-center justify-center bg-muted text-muted-foreground">
                    <Gamepad2Icon aria-hidden className="size-10" />
                </div>
            )}
            <CardHeader>
                <CardTitle>{game.name}</CardTitle>
                {game.description && <CardDescription>{game.description}</CardDescription>}
                <CardAction>
                    <FavoriteToggle game={game} favorite={favorite} />
                </CardAction>
            </CardHeader>
            <CardContent className="mt-auto flex flex-wrap gap-1.5">
                {!game.playable && <Badge variant="outline">Coming soon</Badge>}
                <Badge variant="secondary">
                    {game.max_players === 1 ? (
                        <UserIcon data-icon="inline-start" />
                    ) : (
                        <UsersIcon data-icon="inline-start" />
                    )}
                    {playerCount(game)}
                </Badge>
                {game.minutes > 0 && (
                    <Badge variant="secondary">
                        <ClockIcon data-icon="inline-start" />
                        {game.minutes} min
                    </Badge>
                )}
                {game.requires_sockets && (
                    <Badge variant="secondary">
                        <RadioIcon data-icon="inline-start" />
                        Needs sockets
                    </Badge>
                )}
            </CardContent>
            {game.playable && (
                <CardFooter>
                    {game.section === 'multiplayer' ? (
                        <CreateRoomButton game={game} />
                    ) : (
                        <Button asChild>
                            <Link href={`/${game.id}`}>
                                <PlayIcon
                                    data-icon="inline-start"
                                    className="motion-safe:transition-transform motion-safe:group-hover/button:translate-x-0.5 motion-safe:group-hover/button:scale-125"
                                />
                                Play
                            </Link>
                        </Button>
                    )}
                </CardFooter>
            )}
        </Card>
    );
}

function playerCount({ min_players: min, max_players: max }: HubGame) {
    if (min !== max) {
        return `${min}–${max} players`;
    }

    return max === 1 ? '1 player' : `${max} players`;
}
