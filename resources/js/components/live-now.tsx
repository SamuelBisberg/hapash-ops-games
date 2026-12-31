import { Link, usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

import { NicknameButton } from '@/components/nickname-button';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader } from '@/components/ui/empty';
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@/components/ui/item';
import { Toaster } from '@/components/ui/sonner';
import { useResultPopUps } from '@/hooks/use-result-pop-ups';
import { useUpdates } from '@/hooks/use-updates';
import { cn } from '@/lib/utils';
import type { LiveMatch, MatchResult } from '@/types/live';

/**
 * The Matches being played, checked again every 30 seconds while it is on screen, and, with
 * sockets on, as soon as something changes. The same check brings the results that pop up.
 * Hidden, it lists nothing but goes on checking and popping up.
 */
export function LiveNow({ matches, hidden }: { matches: LiveMatch[]; hidden: boolean }) {
    const popUp = useResultPopUps();
    const check = {
        only: ['live', 'results'],
        onSuccess: ({ props }: { props: object }) => popUp((props as { results: MatchResult[] }).results),
    };

    usePoll(30_000, check);
    const refresh = useUpdates('hub', check);

    // What the page holds may be old: the browser keeps it for Back, and the switch may have
    // been off. The answer also tells which results there are no pop-ups for.
    useEffect(() => {
        refresh();
    }, [refresh]);

    return (
        // Out of the flow while hidden, so that it leaves no gap above the grid.
        <div className={cn('flex min-w-0 flex-col', hidden && 'absolute')}>
            <Toaster />
            {!hidden && (
                <section aria-labelledby="live-now" className="flex min-w-0 flex-col gap-2">
                    <h2 id="live-now" className="font-heading text-sm font-semibold">
                        Live Now
                    </h2>
                    {matches.length === 0 ? (
                        <Empty className="border py-3">
                            <EmptyHeader>
                                <EmptyDescription>No Matches are being played right now.</EmptyDescription>
                            </EmptyHeader>
                        </Empty>
                    ) : (
                        <ItemGroup className="flex-row items-stretch overflow-x-auto pb-1">
                            {matches.map((match) => (
                                <Item
                                    key={match.room}
                                    variant="outline"
                                    size="sm"
                                    role="listitem"
                                    className="w-72 shrink-0"
                                >
                                    <ItemContent className="min-w-0">
                                        <ItemTitle>{match.game}</ItemTitle>
                                        <ItemDescription>{match.progress}</ItemDescription>
                                        <Players players={match.players} />
                                    </ItemContent>
                                    <ItemActions>
                                        <Join match={match} />
                                    </ItemActions>
                                </Item>
                            ))}
                        </ItemGroup>
                    )}
                </section>
            )}
        </div>
    );
}

function Players({ players }: { players: LiveMatch['players'] }) {
    return (
        <ul className="flex flex-wrap gap-1.5">
            {players.map(({ nickname, score, leads }, seat) => (
                <li key={seat} className="flex max-w-full">
                    <Badge variant={leads ? 'default' : 'secondary'}>
                        <bdi>{nickname}</bdi>
                        {leads && ' leads'}
                        {score !== null && ` · ${counted(score, leads ? 'point' : 'win')}`}
                    </Badge>
                </li>
            ))}
        </ul>
    );
}

function counted(count: number, noun: string) {
    return `${count} ${noun}${count === 1 ? '' : 's'}`;
}

function Join({ match: { room, game, full, yours } }: { match: LiveMatch }) {
    const url = `/live/${room}/join-request`;

    if (yours) {
        return (
            <Button variant="outline" asChild>
                <Link href={url}>{yours === 'member' ? 'Back to Room' : 'View request'}</Link>
            </Button>
        );
    }

    if (full) {
        return (
            <Button variant="outline" disabled>
                Room full
            </Button>
        );
    }

    return (
        <NicknameButton url={url} title={`Ask to join a ${game} Room`} variant="outline">
            Ask to join
        </NicknameButton>
    );
}
