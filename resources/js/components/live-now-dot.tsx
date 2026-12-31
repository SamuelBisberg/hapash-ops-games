import { usePage } from '@inertiajs/react';

import { setLiveNowShown, useLiveNowShown } from '@/hooks/use-live-now';
import { cn } from '@/lib/utils';

/** The Live Now switch on the edge of the avatar, on the Hub. It glows while the list is shown. */
export function LiveNowDot() {
    const { component } = usePage();
    const shown = useLiveNowShown();

    if (component !== 'Hub') {
        return null;
    }

    return (
        <button
            type="button"
            role="switch"
            aria-checked={shown}
            aria-label="Live Now"
            title={shown ? 'Live Now is on' : 'Live Now is off'}
            onClick={() => setLiveNowShown(!shown)}
            className="absolute -top-1.5 -left-1.5 flex size-6 items-center justify-center rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
            <span
                className={cn(
                    'size-3 rounded-full border-2 border-background',
                    shown ? 'bg-green-500 shadow-[0_0_8px_2px] shadow-green-500/70' : 'bg-muted-foreground',
                )}
            />
        </button>
    );
}
