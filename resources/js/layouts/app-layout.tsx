import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Wordmark } from '@/components/wordmark';

export default function AppLayout({ children }: { children: ReactNode }) {
    return (
        <div className="flex min-h-svh flex-col">
            <header className="flex h-14 items-center justify-between gap-4 border-b px-4 md:px-6">
                <Link href="/">
                    <Wordmark />
                </Link>
            </header>
            <main className="flex flex-1 flex-col p-4 md:p-6">{children}</main>
        </div>
    );
}
