import { SettingsIcon } from 'lucide-react';
import { useEffect, useState } from 'react';

import { SettingsDialog } from '@/components/settings/settings-dialog';
import { Button } from '@/components/ui/button';
import { UserMenu } from '@/components/user-menu';
import type { User } from '@/types/inertia';

/** The top bar of a logged-in Player. Guests get none of it, the settings shortcut included. */
export function AccountControls({ user }: { user: User }) {
    const [settingsOpen, setSettingsOpen] = useState(false);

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
        <>
            <SettingsDialog user={user} open={settingsOpen} onOpenChange={setSettingsOpen}>
                <Button variant="ghost" size="icon" aria-label="Settings" aria-keyshortcuts="Control+, Meta+,">
                    <SettingsIcon />
                </Button>
            </SettingsDialog>
            <UserMenu user={user} onOpenSettings={() => setSettingsOpen(true)} />
        </>
    );
}
