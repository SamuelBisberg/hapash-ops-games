import { Link, usePoll } from '@inertiajs/react';

import { NicknameButton } from '@/components/nickname-button';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader } from '@/components/ui/empty';
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@/components/ui/item';
import type { LiveMatch } from '@/types/live';

/** The Matches being played, checked again every 30 seconds while it is on screen. */
export function LiveNow({ matches }: { matches: LiveMatch[] }) {
    usePoll(30_000, { only: ['live'] });

    return (
        <section aria-labelledby="live-now" className="flex flex-col gap-3">
            <h2 id="live-now" className="font-heading text-lg font-semibold">
                Live Now
            </h2>
            {matches.length === 0 ? (
                <Empty className="border">
                    <EmptyHeader>
                        <EmptyDescription>No Matches are being played right now.</EmptyDescription>
                    </EmptyHeader>
                </Empty>
            ) : (
                <ItemGroup>
                    {matches.map((match) => (
                        <Item key={match.room} variant="outline" role="listitem">
                            <ItemContent className="min-w-48">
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

/** What the Player can do about a listed Match. */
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
