import { router } from '@inertiajs/react';
import { TimerIcon } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Badge } from '@/components/ui/badge';

/** The time the Turn or Round still has, counting down between the Room's updates. */
export function TimeLeft({ seconds }: { seconds: number }) {
    const [left, setLeft] = useState(seconds);

    useEffect(() => {
        const endsAt = performance.now() + seconds * 1000;
        const count = () => setLeft(Math.max(0, (endsAt - performance.now()) / 1000));
        count();
        const counting = setInterval(count, 250);
        // The server applies what has run out when it's next asked, so ask as soon as it has.
        const checkBack = setTimeout(() => router.reload({ only: ['room'] }), seconds * 1000);

        return () => {
            clearInterval(counting);
            clearTimeout(checkBack);
        };
    }, [seconds]);

    return (
        <Badge variant={left <= 5 ? 'destructive' : 'secondary'} className="self-center tabular-nums" role="timer">
            <TimerIcon data-icon="inline-start" />
            {Math.ceil(left)} s left
        </Badge>
    );
}
