import { router, usePage } from '@inertiajs/react';
import { HeartIcon, XIcon } from 'lucide-react';
import { useEffect } from 'react';

import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Item, ItemActions, ItemContent, ItemGroup, ItemTitle } from '@/components/ui/item';
import { Spinner } from '@/components/ui/spinner';
import { fillFavoritesGap } from '@/lib/hub-query';
import type { FavoriteGame } from '@/types/games';

export function FavoritesSection() {
    const {
        url,
        props: { favorite_games: games },
    } = usePage();

    // Asked for on each opening, and again after a visit to another page, which drops them.
    useEffect(() => {
        router.reload({ only: ['favorite_games'] });
    }, [url]);

    if (games === undefined) {
        return <Spinner className="m-auto" />;
    }

    if (games.length === 0) {
        return (
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <HeartIcon />
                    </EmptyMedia>
                    <EmptyTitle>No Favorites yet</EmptyTitle>
                    <EmptyDescription>Press the heart on a Game in the Hub to add it here.</EmptyDescription>
                </EmptyHeader>
            </Empty>
        );
    }

    return (
        <ItemGroup aria-label="Favorites">
            {games.map((game) => (
                <Item key={game.id} role="listitem" variant="outline" className="flex-nowrap">
                    <ItemContent className="min-w-0">
                        <ItemTitle>{game.name}</ItemTitle>
                    </ItemContent>
                    <ItemActions>
                        <Button
                            variant="ghost"
                            size="icon"
                            aria-label={`Remove ${game.name} from Favorites`}
                            onClick={() => remove(game)}
                        >
                            <XIcon />
                        </Button>
                    </ItemActions>
                </Item>
            ))}
        </ItemGroup>
    );
}

function remove({ id }: FavoriteGame) {
    router
        // The Hub under the dialog, if that is the page, empties the heart at once.
        .optimistic<{ favorites?: string[]; favorite_games?: FavoriteGame[] }>(({ favorites, favorite_games }) => ({
            favorites: favorites?.filter((other) => other !== id),
            favorite_games: favorite_games?.filter((game) => game.id !== id),
        }))
        .delete(`/favorites/${id}`, {
            only: ['favorites', 'favorite_games'],
            preserveScroll: true,
            async: true,
            onSuccess: fillFavoritesGap,
        });
}
