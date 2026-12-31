import type { ReactNode } from 'react';

import { PlayerAvatar } from '@/components/player-avatar';
import { RemovePlayerButton } from '@/components/remove-player-button';
import { Badge } from '@/components/ui/badge';
import { Card, CardAction, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Item, ItemActions, ItemContent, ItemGroup, ItemMedia, ItemTitle } from '@/components/ui/item';
import { ScrollArea } from '@/components/ui/scroll-area';
import type { RoomPlayer } from '@/types/rooms';

interface Props {
    code: string;
    players: RoomPlayer[];
    capacity: number;
    playing: boolean;
    /** True when the one looking is the Host, who can remove the others. */
    host: boolean;
    size?: 'default' | 'sm';
    className?: string;
    /** Sits above the list. */
    before?: ReactNode;
    /** Sits below the list, and scrolls with it. */
    after?: ReactNode;
    /** Stays in view below what scrolls. */
    children?: ReactNode;
}

export function RoomPlayers({
    code,
    players,
    capacity,
    playing,
    host,
    size,
    className,
    before,
    after,
    children,
}: Props) {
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
            <CardContent className="flex flex-col gap-4">
                <ScrollArea className="**:data-[slot=scroll-area-viewport]:max-h-72">
                    <div className="flex flex-col gap-4">
                        {before}
                        <ItemGroup className="gap-1">
                            {players.map((player) => (
                                <Item key={player.id} size="xs" role="listitem">
                                    <ItemMedia>
                                        <PlayerAvatar slug={player.avatar} nickname={player.nickname} />
                                    </ItemMedia>
                                    <ItemContent className="min-w-0">
                                        <ItemTitle>
                                            <bdi className="truncate">{player.nickname}</bdi>
                                        </ItemTitle>
                                    </ItemContent>
                                    <ItemActions>
                                        {player.you && <Badge variant="outline">You</Badge>}
                                        {player.ready && <Badge variant="secondary">Ready</Badge>}
                                        {playing && !player.waits && <Badge variant="secondary">Playing</Badge>}
                                        {!player.plays && (!playing || player.waits) && (
                                            <Badge variant="outline">Sits out</Badge>
                                        )}
                                        {player.waits && player.plays && <Badge variant="outline">Next Match</Badge>}
                                        {player.host && <Badge>Host</Badge>}
                                        {host && !player.you && (
                                            <RemovePlayerButton
                                                code={code}
                                                player={player}
                                                losesTheMatch={playing && !player.waits}
                                            />
                                        )}
                                    </ItemActions>
                                </Item>
                            ))}
                        </ItemGroup>
                        {after}
                    </div>
                </ScrollArea>
                {children}
            </CardContent>
        </Card>
    );
}
