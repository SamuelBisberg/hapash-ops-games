import { CheckIcon, CopyIcon } from 'lucide-react';
import { useRef, useState } from 'react';

import { JoinRequests } from '@/components/join-requests';
import { LeaveRoomButton } from '@/components/leave-room-button';
import { ListingSwitch } from '@/components/listing-switch';
import { type LowestUniqueNumberBoard, LowestUniqueNumberMatch } from '@/components/lowest-unique-number-match';
import { MatchSettings } from '@/components/match-settings';
import { NextMatch } from '@/components/next-match';
import { Newcomers } from '@/components/newcomers';
import { PlayerPicker } from '@/components/player-picker';
import { RemovePlayerButton } from '@/components/remove-player-button';
import { type TicTacToeBoard, TicTacToeMatch } from '@/components/tic-tac-toe-match';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { useUpdates } from '@/hooks/use-updates';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';
import type { Penalty, RoomMatch } from '@/types/rooms';

/** The Match of any Game played in a Room, told apart by its Game. */
type AnyMatch =
    | (RoomMatch<TicTacToeBoard> & { game: 'tic-tac-toe' })
    | (RoomMatch<LowestUniqueNumberBoard> & { game: 'lowest-unique-number' });

interface Room {
    /** Where the Room's screens hear that it has changed. */
    channel: string;
    code: string;
    link: string;
    game: Game;
    capacity: number;
    players: {
        id: number;
        nickname: string;
        host: boolean;
        you: boolean;
        ready: boolean;
        plays: boolean;
        /** True for those who aren't in the Match being played. */
        waits: boolean;
    }[];
    /** The seconds each Turn or Round gets, and what running out of them costs. */
    time_limit: number;
    penalty: Penalty;
    /** The Join Requests, which only the Host is sent. */
    requests: { id: number; nickname: string }[];
    /** True while a Match is being played. */
    playing: boolean;
    /** The latest Match, to those who played in it. */
    match: AnyMatch | null;
    /** Why the Host can't start yet, or null. */
    start_refusal: string | null;
    /** True while the Hub's Live Now list may show the Room. */
    listed: boolean;
    /** What the Host can switch the Room to, or null for anyone else and during a Match. */
    games: Game[] | null;
}

/** A Room: its Lobby between Matches, and the Match while one is on. */
export default function Show({ room }: { room: Room }) {
    // Keeps checking in from a background tab, so that the Player still counts as there.
    useUpdates(room.channel, { only: ['room'] }, 1500);
    // A result stays up until the Player goes back to the Lobby.
    const [seen, setSeen] = useState<number>();
    const me = room.players.find((player) => player.you);

    if (room.match && room.match.id !== seen) {
        const { match } = room;
        const leaveResult = () => setSeen(match.id);
        // Someone already out of the Match has nothing more to lose by leaving.
        const out =
            match.game === 'lowest-unique-number' &&
            match.board.seats.some(
                (seat) => seat.out && match.players.some((player) => player.you && player.seat === seat.seat),
            );

        // Below the board, so that a request arriving doesn't move what is pressed.
        return (
            <>
                {match.game === 'lowest-unique-number' ? (
                    <LowestUniqueNumberMatch code={room.code} match={match} onLeaveResult={leaveResult} />
                ) : (
                    <TicTacToeMatch code={room.code} match={match} onLeaveResult={leaveResult} />
                )}
                <Newcomers players={room.players} />
                <JoinRequests code={room.code} requests={room.requests} className="mx-auto w-full max-w-xs" />
                {me && !match.finished && (
                    <div className="flex flex-col items-center gap-1">
                        <LeaveRoomButton code={room.code} playerId={me.id} />
                        {!out && <p className="text-sm text-muted-foreground">Leaving now loses the Match.</p>}
                    </div>
                )}
            </>
        );
    }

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
                    <ListingSwitch code={room.code} listed={room.listed} editable={Boolean(me?.host)} />
                </CardContent>
            </Card>
            <JoinRequests code={room.code} requests={room.requests} />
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
                                {player.ready && <Badge variant="secondary">Ready</Badge>}
                                {room.playing && !player.waits && <Badge variant="secondary">Playing</Badge>}
                                {!player.plays && (!room.playing || player.waits) && (
                                    <Badge variant="outline">Sits out</Badge>
                                )}
                                {player.waits && player.plays && <Badge variant="outline">Next Match</Badge>}
                                {player.host && <Badge>Host</Badge>}
                                {me?.host && !player.you && <RemovePlayerButton code={room.code} player={player} />}
                            </li>
                        ))}
                    </ul>
                </CardContent>
            </Card>
            <MatchSettings
                code={room.code}
                game={room.game.id}
                games={room.games}
                timeLimit={room.time_limit}
                penalty={room.penalty}
                editable={Boolean(me?.host) && !room.playing}
            />
            {me?.host && !room.playing && room.players.length > room.game.max_players && (
                <PlayerPicker code={room.code} game={room.game} players={room.players} />
            )}
            {me && <NextMatch code={room.code} playing={room.playing} me={me} startRefusal={room.start_refusal} />}
            {me && <LeaveRoomButton code={room.code} playerId={me.id} />}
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
