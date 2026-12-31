import { CheckIcon, CopyIcon } from 'lucide-react';
import { QRCodeSVG } from 'qrcode.react';
import { useRef, useState } from 'react';

import { EndMatchButton } from '@/components/end-match-button';
import { HubLink } from '@/components/hub-link';
import { JoinRequests } from '@/components/join-requests';
import { LeaveRoomButton } from '@/components/leave-room-button';
import { ListingSwitch } from '@/components/listing-switch';
import { type LowestUniqueNumberBoard, LowestUniqueNumberMatch } from '@/components/lowest-unique-number-match';
import { MatchSettings } from '@/components/match-settings';
import { NextMatch } from '@/components/next-match';
import { Newcomers } from '@/components/newcomers';
import { PlayerPicker } from '@/components/player-picker';
import { RoomPlayers } from '@/components/room-players';
import { type TicTacToeBoard, TicTacToeMatch } from '@/components/tic-tac-toe-match';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel, FieldSeparator } from '@/components/ui/field';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { useUpdates } from '@/hooks/use-updates';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';
import type { Penalty, RoomMatch, RoomPlayer } from '@/types/rooms';

type AnyMatch =
    | (RoomMatch<TicTacToeBoard> & { game: 'tic-tac-toe' })
    | (RoomMatch<LowestUniqueNumberBoard> & { game: 'lowest-unique-number' });

interface Room {
    channel: string;
    code: string;
    link: string;
    game: Game;
    capacity: number;
    players: RoomPlayer[];
    /** The seconds each Turn or Round gets, and what running out of them costs. */
    time_limit: number;
    penalty: Penalty;
    time_limits: number[];
    /** The Join Requests, which only the Host is sent. */
    requests: { id: number; nickname: string }[];
    playing: boolean;
    /** The latest Match, to those who played in it. */
    match: AnyMatch | null;
    /** Why the Host can't start yet, or null. */
    start_refusal: string | null;
    listed: boolean;
}

export default function Show({ room }: { room: Room }) {
    // Keeps checking in from a background tab, so that the Player still counts as there.
    useUpdates(room.channel, { only: ['room'] }, 1500);
    // A result stays up until the Player goes back to the Lobby.
    const [seen, setSeen] = useState<number>();
    const me = room.players.find((player) => player.you);

    if (room.match && room.match.id !== seen) {
        const { match } = room;
        const { board, out } = played(room.code, match, () => setSeen(match.id));

        // Below the board, so that a request arriving doesn't move what is pressed.
        return (
            <>
                {board}
                <JoinRequests code={room.code} requests={room.requests} className="mx-auto w-full max-w-xs" />
                {me?.host && !match.finished ? (
                    <RoomPlayers
                        code={room.code}
                        players={room.players}
                        capacity={room.capacity}
                        playing={room.playing}
                        host
                        size="sm"
                        className="mx-auto w-full max-w-xs"
                    />
                ) : (
                    <Newcomers players={room.players} />
                )}
                {me?.host && !match.finished && <EndMatchButton action={`/rooms/${room.code}/matches`} />}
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
                    <CardDescription>Share the code, the QR code or the link to fill the Room.</CardDescription>
                </CardHeader>
                <CardContent>
                    <FieldGroup>
                        <div className="flex flex-col items-center gap-3">
                            <QRCodeSVG
                                value={room.link}
                                size={176}
                                marginSize={2}
                                title="QR code to join the Room"
                                className="rounded-lg border"
                            />
                            <p className="font-mono text-4xl font-semibold tracking-widest">
                                <span className="sr-only">Room code </span>
                                {room.code}
                            </p>
                        </div>
                        <InviteLink link={room.link} />
                        <FieldSeparator className="*:data-[slot=field-separator-content]:bg-card">
                            Settings
                        </FieldSeparator>
                        <ListingSwitch code={room.code} listed={room.listed} editable={Boolean(me?.host)} />
                        <MatchSettings
                            code={room.code}
                            timeLimit={room.time_limit}
                            timeLimits={room.time_limits}
                            penalty={room.penalty}
                            editable={Boolean(me?.host) && !room.playing}
                        />
                    </FieldGroup>
                </CardContent>
            </Card>
            <RoomPlayers
                code={room.code}
                players={room.players}
                capacity={room.capacity}
                playing={room.playing}
                host={Boolean(me?.host)}
                before={<JoinRequests code={room.code} requests={room.requests} bare />}
            >
                {me?.host && !room.playing && room.players.length > room.game.max_players && (
                    <PlayerPicker code={room.code} game={room.game} players={room.players} />
                )}
                {me && <NextMatch code={room.code} playing={room.playing} me={me} startRefusal={room.start_refusal} />}
                {/* A Host who sits a Match out can still end it. */}
                {me?.host && room.playing && <EndMatchButton action={`/rooms/${room.code}/matches`} />}
                <div className="flex flex-wrap justify-center gap-2">
                    {!room.playing && <HubLink />}
                    {me && <LeaveRoomButton code={room.code} playerId={me.id} />}
                </div>
            </RoomPlayers>
        </div>
    );
}

/** `out` is true when leaving would lose nothing more, as you are out of the Match already. */
function played(code: string, match: AnyMatch, onLeaveResult: () => void) {
    if (match.game === 'lowest-unique-number') {
        const me = match.players.find((player) => player.you);

        return {
            board: <LowestUniqueNumberMatch code={code} match={match} onLeaveResult={onLeaveResult} />,
            out: match.board.seats.some((seat) => seat.out && seat.seat === me?.seat),
        };
    }

    return { board: <TicTacToeMatch code={code} match={match} onLeaveResult={onLeaveResult} />, out: false };
}

function InviteLink({ link }: { link: string }) {
    const input = useRef<HTMLInputElement>(null);
    const [copied, setCopied] = useState(false);

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(link);
            setCopied(true);
        } catch {
            // Browsers only offer the clipboard over HTTPS. The older command works without it,
            // and if that fails too the link is left selected to copy by hand.
            input.current?.select();
            setCopied(document.execCommand('copy'));
        }
    };

    return (
        <Field>
            <FieldLabel htmlFor="room-link">Link</FieldLabel>
            <InputGroup>
                <InputGroupInput
                    ref={input}
                    id="room-link"
                    value={link}
                    readOnly
                    onFocus={(event) => event.target.select()}
                />
                <InputGroupAddon align="inline-end">
                    <InputGroupButton variant="secondary" onClick={copy}>
                        {copied ? <CheckIcon data-icon="inline-start" /> : <CopyIcon data-icon="inline-start" />}
                        {copied ? 'Copied' : 'Copy'}
                    </InputGroupButton>
                </InputGroupAddon>
            </InputGroup>
        </Field>
    );
}

Show.layout = AppLayout;
