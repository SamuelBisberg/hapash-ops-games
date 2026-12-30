import { usePoll } from '@inertiajs/react';
import { CheckIcon, CopyIcon } from 'lucide-react';
import { useRef, useState } from 'react';

import { LeaveRoomButton } from '@/components/leave-room-button';
import { RemovePlayerButton } from '@/components/remove-player-button';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';

interface Room {
    code: string;
    link: string;
    game: Game;
    capacity: number;
    players: { id: number; nickname: string; host: boolean; you: boolean }[];
}

/** The Lobby: a Room between Matches. */
export default function Show({ room }: { room: Room }) {
    // Keeps checking in from a background tab, so that the Player still counts as there.
    usePoll(1500, { only: ['room'] }, { background: 'continue', mode: 'rest' });
    const you = room.players.find((player) => player.you);

    return (
        <div className="mx-auto flex w-full max-w-md flex-col gap-4">
            <Card>
                <CardHeader>
                    <CardTitle>{room.game.name}</CardTitle>
                    <CardDescription>Share the code or the link to fill the Room.</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                    <p className="text-center font-mono text-4xl font-semibold tracking-widest">
                        <span className="sr-only">Room code </span>
                        {room.code}
                    </p>
                    <InviteLink link={room.link} />
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardTitle>Players</CardTitle>
                    <CardAction>
                        <Badge variant="secondary">
                            {room.players.length} / {room.capacity}
                        </Badge>
                    </CardAction>
                </CardHeader>
                <CardContent>
                    <ul className="flex flex-col gap-3">
                        {room.players.map((player) => (
                            <li key={player.id} className="flex items-center gap-3">
                                <Avatar size="sm">
                                    <AvatarFallback>{Array.from(player.nickname)[0]?.toUpperCase()}</AvatarFallback>
                                </Avatar>
                                <bdi className="min-w-0 flex-1 truncate">{player.nickname}</bdi>
                                {player.you && <Badge variant="outline">You</Badge>}
                                {player.host && <Badge>Host</Badge>}
                                {you?.host && !player.you && <RemovePlayerButton code={room.code} player={player} />}
                            </li>
                        ))}
                    </ul>
                </CardContent>
            </Card>
            {you && <LeaveRoomButton code={room.code} playerId={you.id} />}
        </div>
    );
}

function InviteLink({ link }: { link: string }) {
    const input = useRef<HTMLInputElement>(null);
    const [copied, setCopied] = useState(false);

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(link);
            setCopied(true);
        } catch {
            // Browsers only offer the clipboard over HTTPS, so leave the link ready to copy by hand.
            input.current?.select();
        }
    };

    return (
        <Field>
            <FieldLabel htmlFor="room-link">Link</FieldLabel>
            <div className="flex gap-2">
                <Input ref={input} id="room-link" value={link} readOnly onFocus={(event) => event.target.select()} />
                <Button variant="outline" size="icon" onClick={copy} aria-label={copied ? 'Copied' : 'Copy link'}>
                    {copied ? <CheckIcon /> : <CopyIcon />}
                </Button>
            </div>
        </Field>
    );
}

Show.layout = AppLayout;
