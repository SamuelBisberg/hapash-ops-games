import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AccountControls } from '@/components/account-controls';
import { Button } from '@/components/ui/button';
import { Wordmark } from '@/components/wordmark';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { user } = usePage().props.auth;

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
            <main className="flex flex-1 flex-col p-4 md:p-6">{children}</main>
        </div>
    );
}
