import { router, usePage } from '@inertiajs/react';
import { CircleIcon, HandshakeIcon, PartyPopperIcon, XIcon } from 'lucide-react';
import { useState } from 'react';

import { TimeLeft } from '@/components/time-left';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type { RoomMatch } from '@/types/rooms';

export interface TicTacToeBoard {
    /** The seat that took each square, or null. */
    squares: (number | null)[];
    /** The seat to choose next, or null once the Match is over. */
    turn: number | null;
    /** The three squares that won, or empty. */
    line: number[] | null;
}

// The first seat starts, and is X.
const marks = [
    { name: 'X', Icon: XIcon },
    { name: 'O', Icon: CircleIcon },
];

interface Props {
    code: string;
    match: RoomMatch<TicTacToeBoard>;
    onLeaveResult: () => void;
}

export function TicTacToeMatch({ code, match, onLeaveResult }: Props) {
    const { choice: refusal } = usePage().props.errors;
    const [choosing, setChoosing] = useState(false);

    const { squares, turn, line } = match.board;
    const players = [...match.players].sort((a, b) => a.seat - b.seat);
    const myTurn = players.some((player) => player.you && player.seat === turn);

    function take(square: number) {
        if (choosing) {
            return;
        }

        router.post(
            `/rooms/${code}/choices`,
            { choice: square, step: match.step },
            { preserveScroll: true, onStart: () => setChoosing(true), onFinish: () => setChoosing(false) },
        );
    }

    return (
        <div className="mx-auto flex w-full max-w-xs flex-col gap-4">
            <h1 className="text-center font-heading text-lg font-semibold">Tic-Tac-Toe</h1>
            <ul className="flex flex-col gap-2">
                {players.map((player) => {
                    const { name, Icon } = marks[player.seat];

                    return (
                        <li key={player.seat} className="flex items-center gap-2">
                            <Icon className="size-4" aria-label={name} />
                            <bdi className="min-w-0 flex-1 truncate">{player.nickname}</bdi>
                            {player.you && <Badge variant="outline">You</Badge>}
                            {player.seat === turn && <Badge>Turn</Badge>}
                        </li>
                    );
                })}
            </ul>
            <div role="status">
                {match.finished ? (
                    <Result match={match} />
                ) : (
                    <p className="text-center font-medium">
                        {myTurn ? (
                            'Your Turn'
                        ) : (
                            <>
                                <bdi>{players.find((player) => player.seat === turn)?.nickname}</bdi>&apos;s Turn
                            </>
                        )}
                    </p>
                )}
            </div>
            {match.seconds_left !== null && <TimeLeft seconds={match.seconds_left} />}
            <ul className="grid grid-cols-3 gap-2">
                {squares.map((seat, square) => {
                    const mark = seat === null ? null : marks[seat];
                    const open = myTurn && !mark;

                    return (
                        <li key={square}>
                            <Button
                                variant={line?.includes(square) ? 'default' : mark ? 'secondary' : 'outline'}
                                className="aspect-square h-auto w-full"
                                aria-label={`Square ${square + 1}, ${mark?.name ?? 'empty'}`}
                                aria-disabled={!open}
                                disabled={!mark && !open}
                                onClick={() => open && take(square)}
                            >
                                {mark && <mark.Icon className="size-10" />}
                            </Button>
                        </li>
                    );
                })}
            </ul>
            {refusal && !match.finished && (
                <Alert variant="destructive">
                    <AlertDescription>{refusal}</AlertDescription>
                </Alert>
            )}
            {match.finished && <Button onClick={onLeaveResult}>Back to Lobby</Button>}
        </div>
    );
}

function Result({ match }: { match: RoomMatch<TicTacToeBoard> }) {
    const winner = match.players.find((player) => player.outcome === 'won');
    const inALine = Boolean(match.board.line?.length);
    const full = match.board.squares.every((seat) => seat !== null);

    if (!winner) {
        return (
            <Alert>
                <HandshakeIcon />
                <AlertTitle>It&apos;s a draw</AlertTitle>
                <AlertDescription>
                    {full ? 'Nobody got three in a line.' : 'Three Turns in a row passed without a choice.'}
                </AlertDescription>
            </Alert>
        );
    }

    return (
        <Alert>
            <PartyPopperIcon />
            <AlertTitle>
                {winner.you ? (
                    'You won'
                ) : (
                    <>
                        <bdi>{winner.nickname}</bdi> won
                    </>
                )}
            </AlertTitle>
            <AlertDescription>
                {inALine
                    ? winner.you
                        ? 'Three in a line.'
                        : 'Better luck in the rematch.'
                    : winner.you
                      ? 'The other Player ran out of time or left.'
                      : 'Your time ran out, or you left.'}
            </AlertDescription>
        </Alert>
    );
}
