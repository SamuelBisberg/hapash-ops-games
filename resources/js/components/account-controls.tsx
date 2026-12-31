import { usePage } from '@inertiajs/react';
import { SettingsIcon } from 'lucide-react';
import { useEffect, useState } from 'react';

import { AvatarDialog } from '@/components/avatar-dialog';
import { LiveNowDot } from '@/components/live-now-dot';
import { SettingsDialog } from '@/components/settings/settings-dialog';
import { Button } from '@/components/ui/button';
import { UserMenu } from '@/components/user-menu';
import type { User } from '@/types/inertia';

/** The top bar of a logged-in Player. Guests get none of it, the settings shortcut included. */
export function AccountControls({ user }: { user: User }) {
    const [settingsOpen, setSettingsOpen] = useState(false);
    // A new Account is shown the pictures once.
    const { flash } = usePage();
    const [choosing, setChoosing] = useState(flash.choose_avatar === true);

    useEffect(() => {
        const openOnShortcut = (event: KeyboardEvent) => {
            // Layouts such as Hebrew type another character on the comma key, so the key's place counts too.
            const comma = event.key === ',' || event.code === 'Comma';

            if (comma && (event.ctrlKey || event.metaKey)) {
                event.preventDefault();
                setSettingsOpen(true);
            }
        };

        window.addEventListener('keydown', openOnShortcut);

        return () => window.removeEventListener('keydown', openOnShortcut);
    }, []);

    return (
        <div className="relative">
            <UserMenu user={user} onOpenSettings={() => setSettingsOpen(true)} />
            <LiveNowDot />
            <SettingsDialog user={user} open={settingsOpen} onOpenChange={setSettingsOpen}>
                <Button
                    variant="outline"
                    size="icon-xs"
                    className="absolute -right-1 -bottom-1 size-5 rounded-full bg-background dark:bg-background [&_svg]:size-3"
                    aria-label="Settings"
                    aria-keyshortcuts="Control+, Meta+,"
                >
                    <SettingsIcon />
                </Button>
            </SettingsDialog>
            <AvatarDialog open={choosing} onOpenChange={setChoosing} />
        </div>
    );
}
