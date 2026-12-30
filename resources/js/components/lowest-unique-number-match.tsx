import { router, usePage } from '@inertiajs/react';
import { CheckIcon, HandshakeIcon, PartyPopperIcon } from 'lucide-react';
import { Fragment, useState } from 'react';

import { TimeLeft } from '@/components/time-left';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { RoomMatch } from '@/types/rooms';

export interface LowestUniqueNumberBoard {
    /** The Round being played, counted from 1, or the last once all are over. */
    round: number;
    rounds: number;
    /** The largest number that can be picked, the smallest being 1. */
    highest: number;
    /** What you picked in the open Round, or null. */
    pick: number | null;
    seats: { seat: number; score: number; picked: boolean; out: boolean }[];
    /** The Rounds that have ended: the number each seat picked, and who scored. */
    history: { picks: Record<number, number>; winner: number | null }[];
}

interface Props {
    code: string;
    match: RoomMatch<LowestUniqueNumberBoard>;
    onLeaveResult: () => void;
}

export function LowestUniqueNumberMatch({ code, match, onLeaveResult }: Props) {
    const { choice: refusal } = usePage().props.errors;
    const [choosing, setChoosing] = useState(false);

    const { board } = match;
    const me = match.players.find((player) => player.you);
    const mine = board.seats.find((seat) => seat.seat === me?.seat);
    const playing = !match.finished && !mine?.out;

    function pick(number: number) {
        if (choosing) {
            return;
        }

        router.post(
            `/rooms/${code}/choices`,
            { choice: number, step: match.step },
            { preserveScroll: true, onStart: () => setChoosing(true), onFinish: () => setChoosing(false) },
        );
    }

    return (
        <div className="mx-auto flex w-full max-w-md flex-col gap-4">
            <div className="flex flex-col items-center gap-1 text-center">
                <h1 className="font-heading text-lg font-semibold">Lowest Unique Number</h1>
                <p className="text-sm text-muted-foreground">
                    {!match.finished && `Round ${board.round} of ${board.rounds}. `}The lowest number that only one
                    Player picks scores a point.
                </p>
            </div>
            <div role="status" className="flex flex-col gap-1 text-center">
                {match.finished ? (
                    <Result match={match} />
                ) : (
                    <>
                        <LastRound match={match} />
                        <p className="font-medium">
                            <Prompt board={board} mine={mine} />
                        </p>
                    </>
                )}
            </div>
            {match.seconds_left !== null && <TimeLeft seconds={match.seconds_left} />}
            {playing && (
                <ul className="grid grid-cols-6 gap-1.5">
                    {Array.from({ length: board.highest }, (_, index) => index + 1).map((number) => (
                        <li key={number}>
                            <Button
                                variant={board.pick === number ? 'default' : 'outline'}
                                className="w-full tabular-nums"
                                aria-pressed={board.pick === number}
                                aria-disabled={board.pick !== null}
                                onClick={() => board.pick === null && pick(number)}
                            >
                                {number}
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {refusal && !match.finished && (
                <Alert variant="destructive">
                    <AlertDescription>{refusal}</AlertDescription>
                </Alert>
            )}
            <Scores match={match} />
            {match.finished && <Button onClick={onLeaveResult}>Back to Lobby</Button>}
        </div>
    );
}

function Prompt({ board, mine }: { board: LowestUniqueNumberBoard; mine?: LowestUniqueNumberBoard['seats'][number] }) {
    if (mine?.out) {
        return 'You are out of this Match.';
    }
    if (board.pick === null) {
        return 'Pick a number in secret';
    }

    const waiting = board.seats.filter((seat) => !seat.out && !seat.picked).length;

    return `You picked ${board.pick}. Waiting for ${waiting} more.`;
}

/** Who scored in the Round that just ended. */
function LastRound({ match: { board, players } }: { match: RoomMatch<LowestUniqueNumberBoard> }) {
    const last = board.history.at(-1);
    if (!last) {
        return null;
    }

    const winner = players.find((player) => player.seat === last.winner);

    return (
        <p className="text-sm text-muted-foreground">
            Round {board.history.length}:{' '}
            {winner ? (
                <>
                    <bdi>{winner.nickname}</bdi> scored with {last.picks[winner.seat]}.
                </>
            ) : (
                'nobody scored.'
            )}
        </p>
    );
}

/** Every Player's points and picks. Only your own pick of the open Round is known. */
function Scores({ match: { board, players, finished } }: { match: RoomMatch<LowestUniqueNumberBoard> }) {
    const rounds = Array.from({ length: board.rounds }, (_, index) => index);
    const rows = players
        .flatMap((player) => board.seats.filter((seat) => seat.seat === player.seat).map((seat) => ({ player, seat })))
        .sort((a, b) => Number(a.seat.out) - Number(b.seat.out) || b.seat.score - a.seat.score);

    function cell(round: number, { seat, picked }: LowestUniqueNumberBoard['seats'][number], you: boolean) {
        const ended = board.history[round];

        if (ended) {
            const number = ended.picks[seat];

            if (number === undefined) {
                return <span className="text-muted-foreground">–</span>;
            }

            return ended.winner === seat ? (
                <Badge>
                    {number}
                    <span className="sr-only">, scored</span>
                </Badge>
            ) : (
                number
            );
        }

        if (finished || round !== board.history.length || !picked) {
            return null;
        }

        return you ? board.pick : <CheckIcon className="mx-auto size-4" aria-label="Picked" />;
    }

    return (
        <Table>
            <TableHeader>
                <TableRow>
                    {/* Takes what the numbers leave, so that a long Nickname is cut short rather than them. */}
                    <TableHead className="w-full">Player</TableHead>
                    {rounds.map((round) => (
                        <TableHead key={round} className="min-w-7 px-1 text-center">
                            <span className="sr-only">Round </span>
                            {round + 1}
                        </TableHead>
                    ))}
                    <TableHead className="text-right">Points</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {rows.map(({ player, seat }) => (
                    <TableRow key={seat.seat} data-state={player.you ? 'selected' : undefined}>
                        <TableCell className="max-w-0">
                            <span className="flex items-center gap-1.5">
                                <bdi className="truncate">{player.nickname}</bdi>
                                {player.you && <span className="sr-only">(you)</span>}
                                {seat.out && <Badge variant="outline">Out</Badge>}
                            </span>
                        </TableCell>
                        {rounds.map((round) => (
                            <TableCell key={round} className="px-1 text-center tabular-nums">
                                {cell(round, seat, player.you)}
                            </TableCell>
                        ))}
                        <TableCell className="text-right font-semibold tabular-nums">{seat.score}</TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

function Result({ match: { board, players } }: { match: RoomMatch<LowestUniqueNumberBoard> }) {
    // You are named first.
    const winners = players.filter((player) => player.outcome === 'won').sort((a, b) => Number(b.you) - Number(a.you));
    const stillIn = board.seats.filter((seat) => !seat.out).length;

    if (winners.length === 0) {
        return (
            <Alert>
                <HandshakeIcon />
                <AlertTitle>It&apos;s a draw</AlertTitle>
                <AlertDescription>
                    {stillIn === 0 ? 'Everyone still in ran out of time at once.' : 'Nobody scored a point.'}
                </AlertDescription>
            </Alert>
        );
    }

    return (
        <Alert>
            <PartyPopperIcon />
            <AlertTitle>
                {winners.length === 1 && winners[0].you ? (
                    'You won'
                ) : (
                    <>
                        {winners.map((winner, index) => (
                            <Fragment key={winner.seat}>
                                {index > 0 && (index === winners.length - 1 ? ' and ' : ', ')}
                                <bdi>{winner.you ? 'You' : winner.nickname}</bdi>
                            </Fragment>
                        ))}{' '}
                        {winners.length === 1 ? 'won' : 'share the win'}
                    </>
                )}
            </AlertTitle>
            <AlertDescription>
                {stillIn === 1
                    ? 'Everyone else ran out of time or left.'
                    : `The most points after ${board.rounds} Rounds.`}
            </AlertDescription>
        </Alert>
    );
}
