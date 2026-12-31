import { usePage } from '@inertiajs/react';

import { AvatarDialog } from '@/components/avatar-dialog';
import { LiveNowDot } from '@/components/live-now-dot';
import { PlayerAvatar } from '@/components/player-avatar';
import { Button } from '@/components/ui/button';

export function GuestAvatar() {
    const { avatar } = usePage().props;

    return (
        <div className="relative">
            <AvatarDialog>
                <Button variant="ghost" size="icon" className="size-11 rounded-full" aria-label="Choose your Avatar">
                    <PlayerAvatar slug={avatar} nickname="Guest" className="size-11" />
                </Button>
            </AvatarDialog>
            <LiveNowDot />
        </div>
    );
}
