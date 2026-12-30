import { RemovePlayerButton } from '@/components/remove-player-button';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Card, CardAction, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { RoomPlayer } from '@/types/rooms';

interface Props {
    code: string;
    players: RoomPlayer[];
    capacity: number;
    /** True while a Match is being played. */
    playing: boolean;
    /** True when the one looking is the Host, who can remove the others. */
    host: boolean;
    size?: 'default' | 'sm';
    className?: string;
}

/** Everyone in the Room, and what each is to the Match being played or the next one. */
export function RoomPlayers({ code, players, capacity, playing, host, size, className }: Props) {
    return (
        <Card size={size} className={className}>
            <CardHeader>
                <CardTitle>Players</CardTitle>
                <CardAction>
                    <Badge variant="secondary">
                        {players.length} / {capacity}
                    </Badge>
                </CardAction>
            </CardHeader>
            <CardContent>
                <ul className="flex flex-col gap-3">
                    {players.map((player) => (
                        <li key={player.id} className="flex items-center gap-3">
                            <Avatar size="sm">
                                <AvatarFallback>{Array.from(player.nickname)[0]?.toUpperCase()}</AvatarFallback>
                            </Avatar>
                            <bdi className="min-w-0 flex-1 truncate">{player.nickname}</bdi>
                            {player.you && <Badge variant="outline">You</Badge>}
                            {player.ready && <Badge variant="secondary">Ready</Badge>}
                            {playing && !player.waits && <Badge variant="secondary">Playing</Badge>}
                            {!player.plays && (!playing || player.waits) && <Badge variant="outline">Sits out</Badge>}
                            {player.waits && player.plays && <Badge variant="outline">Next Match</Badge>}
                            {player.host && <Badge>Host</Badge>}
                            {host && !player.you && (
                                <RemovePlayerButton
                                    code={code}
                                    player={player}
                                    losesTheMatch={playing && !player.waits}
                                />
                            )}
                        </li>
                    ))}
                </ul>
            </CardContent>
        </Card>
    );
}
