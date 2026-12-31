import { Link, usePage } from '@inertiajs/react';
import { CircleAlertIcon, InfoIcon } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { AccountControls } from '@/components/account-controls';
import { GameSearch } from '@/components/game-search';
import { GuestAvatar } from '@/components/guest-avatar';
import { JoinGame } from '@/components/join-game';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Wordmark } from '@/components/wordmark';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { component, props } = usePage();
    const { user } = props.auth;
    const notice = useNotice();
    // Why the Player couldn't get into a Room, or ask to.
    const refusal = props.errors.code ?? props.errors.live;

    return (
        <div className="flex min-h-svh flex-col">
            <header className="flex min-h-14 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b px-4 py-2 md:px-6">
                <Link href="/">
                    <Wordmark />
                </Link>
                {component === 'Hub' && (
                    // On a phone it takes a row of its own, under the rest.
                    <GameSearch className="order-last sm:order-none sm:ml-auto sm:max-w-xs sm:flex-1" />
                )}
                <div className="ml-auto flex items-center gap-2">
                    {component === 'Hub' && <JoinGame />}
                    {user ? (
                        <AccountControls user={user} />
                    ) : (
                        <>
                            <Button variant="ghost" asChild>
                                <Link href="/login">Log in</Link>
                            </Button>
                            <GuestAvatar />
                        </>
                    )}
                </div>
            </header>
            <main className="flex flex-1 flex-col gap-4 p-4 md:p-6">
                {notice && (
                    <Alert className="mx-auto max-w-2xl">
                        <InfoIcon />
                        <AlertDescription>{notice}</AlertDescription>
                    </Alert>
                )}
                {refusal && (
                    <Alert variant="destructive" className="mx-auto max-w-2xl">
                        <CircleAlertIcon />
                        <AlertDescription>{refusal}</AlertDescription>
                    </Alert>
                )}
                {children}
            </main>
        </div>
    );
}

/** Something a Player has to know about their Account, such as after it was linked to a provider. */
function useNotice() {
    const { url, flash } = usePage();
    // A check for news, such as the Hub's, drops the flash, so it is held for as long as the Player stays.
    const [held, setHeld] = useState<{ url: string; notice: string }>();

    if (typeof flash.notice === 'string' && flash.notice !== held?.notice) {
        setHeld({ url, notice: flash.notice });
    } else if (held && held.url !== url) {
        setHeld(undefined);
    }

    return held?.notice;
}
