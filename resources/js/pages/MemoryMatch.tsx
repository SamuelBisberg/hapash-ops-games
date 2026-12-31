import { router, usePage } from '@inertiajs/react';
import {
    AnchorIcon,
    BrainIcon,
    BugIcon,
    CatIcon,
    CoffeeIcon,
    HeadphonesIcon,
    LightbulbIcon,
    PartyPopperIcon,
    PizzaIcon,
    RocketIcon,
} from 'lucide-react';
import { useState } from 'react';

import { EndMatchButton } from '@/components/end-match-button';
import { HubLink } from '@/components/hub-link';
import { clock, MatchTime, NewMatch } from '@/components/single-player-match';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';

interface Card {
    /** Which picture the card shows, or null while it is face down. */
    face: number | null;
    matched: boolean;
}

interface Match {
    id: number;
    board: { cards: Card[]; moves: number };
    seconds: number;
    finished: boolean;
}

const pictures = [
    { name: 'anchor', Icon: AnchorIcon },
    { name: 'bug', Icon: BugIcon },
    { name: 'cat', Icon: CatIcon },
    { name: 'coffee', Icon: CoffeeIcon },
    { name: 'headphones', Icon: HeadphonesIcon },
    { name: 'light bulb', Icon: LightbulbIcon },
    { name: 'pizza', Icon: PizzaIcon },
    { name: 'rocket', Icon: RocketIcon },
];

export default function MemoryMatch({ game, match }: { game: Game; match: Match | null }) {
    if (!match) {
        return (
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <BrainIcon />
                    </EmptyMedia>
                    <EmptyTitle>{game.name}</EmptyTitle>
                    <EmptyDescription>Find the 8 pairs in as few moves as you can.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <NewMatch action="/memory-match" label="Start" />
                    <HubLink />
                </EmptyContent>
            </Empty>
        );
    }

    return (
        <div className="mx-auto flex w-full max-w-md flex-col gap-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h1 className="font-heading text-lg font-semibold">{game.name}</h1>
                <div className="flex gap-2">
                    <Badge variant="secondary">Moves: {match.board.moves}</Badge>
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
            {match.finished && (
                <Alert>
                    <PartyPopperIcon />
                    <AlertTitle>All pairs found</AlertTitle>
                    <AlertDescription>
                        {match.board.moves} moves in {clock(match.seconds)}.
                    </AlertDescription>
                </Alert>
            )}
            <Board cards={match.board.cards} />
            <NewMatch action="/memory-match" label="New Match" />
            {match.finished ? <HubLink /> : <EndMatchButton action="/memory-match" />}
        </div>
    );
}

MemoryMatch.layout = AppLayout;

function Board({ cards }: { cards: Card[] }) {
    const { card: refusal } = usePage().props.errors;
    const [flipping, setFlipping] = useState(false);

    function flip(card: number) {
        if (flipping) {
            return;
        }

        router.post(
            '/memory-match/flips',
            { card },
            { preserveScroll: true, onStart: () => setFlipping(true), onFinish: () => setFlipping(false) },
        );
    }

    return (
        <>
            <ul className="grid grid-cols-4 gap-2">
                {cards.map(({ face, matched }, index) => {
                    const picture = face === null ? null : pictures[face];

                    return (
                        <li key={index}>
                            <Button
                                variant={picture ? 'secondary' : 'outline'}
                                className="aspect-square h-auto w-full"
                                aria-label={`Card ${index + 1}, ${picture?.name ?? 'face down'}${matched ? ', matched' : ''}`}
                                disabled={matched}
                                onClick={() => !picture && flip(index)}
                            >
                                {picture && <picture.Icon className="size-8" />}
                            </Button>
                        </li>
                    );
                })}
            </ul>
            {refusal && (
                <Alert variant="destructive">
                    <AlertDescription>{refusal}</AlertDescription>
                </Alert>
            )}
        </>
    );
}
