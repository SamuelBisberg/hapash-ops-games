import { Form } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export function NewMatch({ action, label }: { action: string; label: string }) {
    return (
        <Form action={action} method="post" className="flex justify-center">
            {({ processing }) => (
                <Button type="submit" disabled={processing}>
                    {processing && <Spinner data-icon="inline-start" />}
                    {label}
                </Button>
            )}
        </Form>
    );
}

/** Counts on from the seconds the server told, for as long as the Match is running. */
export function MatchTime({ seconds, running }: { seconds: number; running: boolean }) {
    const [elapsed, setElapsed] = useState(seconds);

    useEffect(() => {
        if (!running) {
            return;
        }

        const since = Date.now() - seconds * 1000;
        const timer = setInterval(() => setElapsed(Math.floor((Date.now() - since) / 1000)), 500);

        return () => clearInterval(timer);
    }, [seconds, running]);

    return clock(running ? elapsed : seconds);
}

export function clock(seconds: number) {
    return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}
