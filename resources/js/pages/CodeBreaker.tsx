import { router, usePage } from '@inertiajs/react';
import {
    CircleIcon,
    DiamondIcon,
    HeartIcon,
    KeyRoundIcon,
    PartyPopperIcon,
    SquareIcon,
    StarIcon,
    TriangleIcon,
} from 'lucide-react';
import { useState } from 'react';

import { EndMatchButton } from '@/components/end-match-button';
import { HubLink } from '@/components/hub-link';
import { clock, MatchTime, NewMatch } from '@/components/single-player-match';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { cn } from '@/lib/utils';
import type { Game } from '@/types/games';

interface Guess {
    pegs: number[];
    exact: number;
    partial: number;
}

interface Match {
    id: number;
    board: { guesses: Guess[]; code: number[] | null; limit: number; colours: number };
    seconds: number;
    finished: boolean;
}

const codeLength = 4;

// Each colour has a shape of its own, so that it can be told apart without colour vision.
const colours = [
    { name: 'red circle', Icon: CircleIcon, className: 'text-red-600 dark:text-red-400' },
    { name: 'blue square', Icon: SquareIcon, className: 'text-blue-600 dark:text-blue-400' },
    { name: 'green triangle', Icon: TriangleIcon, className: 'text-green-600 dark:text-green-400' },
    { name: 'yellow star', Icon: StarIcon, className: 'text-yellow-600 dark:text-yellow-400' },
    { name: 'purple diamond', Icon: DiamondIcon, className: 'text-purple-600 dark:text-purple-400' },
    { name: 'pink heart', Icon: HeartIcon, className: 'text-pink-600 dark:text-pink-400' },
];

export default function CodeBreaker({ game, match }: { game: Game; match: Match | null }) {
    if (!match) {
        return (
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <KeyRoundIcon />
                    </EmptyMedia>
                    <EmptyTitle>{game.name}</EmptyTitle>
                    <EmptyDescription>
                        Guess the hidden code of 4 colours. A colour may appear more than once.
                    </EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <NewMatch action="/code-breaker" label="Start" />
                    <HubLink />
                </EmptyContent>
            </Empty>
        );
    }

    const { guesses, code, limit } = match.board;
    const solved = guesses.at(-1)?.exact === codeLength;

    return (
        <div className="mx-auto flex w-full max-w-md flex-col gap-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h1 className="font-heading text-lg font-semibold">{game.name}</h1>
                <div className="flex gap-2">
                    <Badge variant="secondary">
                        Guesses: {guesses.length}/{limit}
                    </Badge>
                    <Badge variant="secondary">
                        Time:{' '}
                        <MatchTime
                            key={`${match.id}:${match.seconds}`}
                            seconds={match.seconds}
                            running={!match.finished}
                        />
                    </Badge>
                </div>
            </div>
            {code && (
                <Alert>
                    {solved ? <PartyPopperIcon /> : <KeyRoundIcon />}
                    <AlertTitle>{solved ? 'Code cracked' : 'Out of guesses'}</AlertTitle>
                    <AlertDescription>
                        {solved
                            ? `${guesses.length} ${guesses.length === 1 ? 'guess' : 'guesses'} in ${clock(match.seconds)}.`
                            : 'The code was:'}
                        <Pegs pegs={code} />
                    </AlertDescription>
                </Alert>
            )}
            {guesses.length > 0 && <History guesses={guesses} />}
            {!match.finished && <NextGuess key={match.id} length={codeLength} choices={match.board.colours} />}
            <NewMatch action="/code-breaker" label="New Match" />
            {match.finished ? <HubLink /> : <EndMatchButton action="/code-breaker" />}
        </div>
    );
}

CodeBreaker.layout = AppLayout;

function Peg({ colour }: { colour: number }) {
    const { name, Icon, className } = colours[colour];

    return <Icon role="img" aria-label={name} className={cn('size-7 fill-current', className)} />;
}

function Pegs({ pegs }: { pegs: number[] }) {
    return (
        <span className="flex gap-2">
            {pegs.map((colour, index) => (
                <Peg key={index} colour={colour} />
            ))}
        </span>
    );
}

function History({ guesses }: { guesses: Guess[] }) {
    return (
        <ol className="flex flex-col gap-2">
            {guesses.map(({ pegs, exact, partial }, index) => (
                <li key={index} className="flex items-center justify-between gap-2 rounded-lg border p-2">
                    <Pegs pegs={pegs} />
                    <span className="flex flex-wrap justify-end gap-1.5">
                        <Badge variant={exact > 0 ? 'default' : 'outline'}>{exact} in place</Badge>
                        <Badge variant={partial > 0 ? 'secondary' : 'outline'}>{partial} misplaced</Badge>
                    </span>
                </li>
            ))}
        </ol>
    );
}

function NextGuess({ length, choices }: { length: number; choices: number }) {
    const { pegs: refusal } = usePage().props.errors;
    const [slots, setSlots] = useState<(number | null)[]>(() => Array(length).fill(null));
    const [guessing, setGuessing] = useState(false);
    const empty = slots.indexOf(null);

    function fill(slot: number, colour: number | null) {
        setSlots(slots.map((current, index) => (index === slot ? colour : current)));
    }

    function guess() {
        router.post(
            '/code-breaker/guesses',
            { pegs: slots },
            {
                preserveScroll: true,
                onStart: () => setGuessing(true),
                onSuccess: () => setSlots(Array(length).fill(null)),
                onFinish: () => setGuessing(false),
            },
        );
    }

    return (
        <div className="flex flex-col items-center gap-3">
            <div className="flex gap-2">
                {slots.map((colour, slot) => (
                    <Button
                        key={slot}
                        variant="outline"
                        className="size-14"
                        aria-label={`Peg ${slot + 1}, ${colour === null ? 'empty' : `${colours[colour].name}, remove`}`}
                        onClick={() => fill(slot, null)}
                    >
                        {colour !== null && <Peg colour={colour} />}
                    </Button>
                ))}
            </div>
            <div className="flex flex-wrap justify-center gap-2">
                {colours.slice(0, choices).map(({ name }, colour) => (
                    <Button
                        key={name}
                        variant="secondary"
                        size="icon-lg"
                        aria-label={`Add ${name}`}
                        disabled={empty === -1}
                        onClick={() => fill(empty, colour)}
                    >
                        <Peg colour={colour} />
                    </Button>
                ))}
            </div>
            <Button disabled={empty !== -1 || guessing} onClick={guess}>
                {guessing && <Spinner data-icon="inline-start" />}
                Guess
            </Button>
            {refusal && (
                <Alert variant="destructive">
                    <AlertDescription>{refusal}</AlertDescription>
                </Alert>
            )}
        </div>
    );
}
