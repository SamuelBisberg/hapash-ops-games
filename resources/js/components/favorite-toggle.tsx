import { Link, router, usePage } from '@inertiajs/react';
import { HeartIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Toggle } from '@/components/ui/toggle';
import { fillFavoritesGap } from '@/lib/hub-query';
import type { HubGame } from '@/types/games';

/** The heart on a Game's card. A Guest who presses it is invited to have an Account. */
export function FavoriteToggle({ game, favorite }: { game: HubGame; favorite: boolean }) {
    const { user } = usePage().props.auth;
    const [inviting, setInviting] = useState(false);

    // Only the Favorites are asked for again, so the Games loaded stay as they are.
    const change = (add: boolean) => {
        const url = `/favorites/${game.id}`;
        const options = { only: ['favorites'], preserveScroll: true, async: true };
        const visit = router.optimistic<{ favorites: string[] }>(({ favorites }) => ({
            favorites: add ? [...favorites, game.id] : favorites.filter((id) => id !== game.id),
        }));

        if (add) {
            visit.post(url, {}, options);
        } else {
            visit.delete(url, { ...options, onSuccess: fillFavoritesGap });
        }
    };

    return (
        <>
            <Toggle
                pressed={favorite}
                onPressedChange={(pressed) => (user ? change(pressed) : setInviting(true))}
                aria-label={`Favorite ${game.name}`}
            >
                <HeartIcon className="group-aria-pressed/toggle:fill-current" />
            </Toggle>
            <Dialog open={inviting} onOpenChange={setInviting}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Keep your Favorites</DialogTitle>
                        <DialogDescription>Log in or sign up to mark {game.name} as a Favorite.</DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" asChild>
                            <Link href="/login">Log in</Link>
                        </Button>
                        <Button asChild>
                            <Link href="/register">Sign up</Link>
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </>
    );
}
