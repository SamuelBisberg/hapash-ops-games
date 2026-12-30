import { Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-svh flex-col">
            <Empty>
                <EmptyHeader>
                    <EmptyTitle>{error.status}</EmptyTitle>
                    <EmptyDescription>{error.message}</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <Button variant="outline" asChild>
                        <Link href="/">Back to the Hub</Link>
                    </Button>
                </EmptyContent>
            </Empty>
        </main>
    );
}
