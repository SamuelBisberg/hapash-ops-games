import { Link, usePage } from '@inertiajs/react';
import { CircleAlertIcon, InfoIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { AccountControls } from '@/components/account-controls';
import { RoomCodeForm } from '@/components/room-code-form';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Wordmark } from '@/components/wordmark';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { component, props } = usePage();
    const { user } = props.auth;
    // Something a Player has to know about their Account, such as after it was linked to a provider.
    const { notice } = usePage().flash;

    return (
        <div className="flex min-h-svh flex-col">
            <header className="flex min-h-14 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b px-4 py-2 md:px-6">
                <Link href="/">
                    <Wordmark />
                </Link>
                {/* On a phone the code field takes a line of its own. */}
                {component === 'Hub' && (
                    <RoomCodeForm className="order-last w-full sm:order-none sm:ml-auto sm:w-auto" />
                )}
                <div className="flex items-center gap-2">
                    {user ? (
                        <AccountControls user={user} />
                    ) : (
                        <Button variant="ghost" asChild>
                            <Link href="/login">Log in</Link>
                        </Button>
                    )}
                </div>
            </header>
            <main className="flex flex-1 flex-col gap-4 p-4 md:p-6">
                {typeof notice === 'string' && (
                    <Alert className="mx-auto max-w-2xl">
                        <InfoIcon />
                        <AlertDescription>{notice}</AlertDescription>
                    </Alert>
                )}
                {/* Why the Player couldn't get into a Room. */}
                {props.errors.code && (
                    <Alert variant="destructive" className="mx-auto max-w-2xl">
                        <CircleAlertIcon />
                        <AlertDescription>{props.errors.code}</AlertDescription>
                    </Alert>
                )}
                {children}
            </main>
        </div>
    );
}
