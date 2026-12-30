import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Card, CardContent } from '@/components/ui/card';
import { Wordmark } from '@/components/wordmark';

export default function AuthLayout({ children }: { children: ReactNode }) {
    const { auth_image } = usePage().props.brand;

    return (
        <main className="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 md:p-10">
            <Link href="/">
                <Wordmark />
            </Link>
            <Card className="w-full max-w-sm overflow-hidden p-0 md:max-w-4xl">
                <CardContent className="grid p-0 md:grid-cols-2">
                    <div className="p-6 md:p-8">{children}</div>
                    <div className="relative hidden bg-muted md:block">
                        <img
                            src={auth_image}
                            alt=""
                            className="absolute inset-0 h-full w-full object-cover dark:brightness-[0.2] dark:grayscale"
                        />
                    </div>
                </CardContent>
            </Card>
        </main>
    );
}
