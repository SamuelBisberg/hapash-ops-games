import { Link, usePage } from '@inertiajs/react';
import { InfoIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { AccountControls } from '@/components/account-controls';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Wordmark } from '@/components/wordmark';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { user } = usePage().props.auth;
    // Something a Player has to know about their Account, such as after it was linked to a provider.
    const { notice } = usePage().flash;

    return (
        <div className="flex min-h-svh flex-col">
            <header className="flex h-14 items-center justify-between gap-4 border-b px-4 md:px-6">
                <Link href="/">
                    <Wordmark />
                </Link>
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
                {children}
            </main>
        </div>
    );
}
