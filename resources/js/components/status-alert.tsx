import { usePage } from '@inertiajs/react';
import { CircleCheckIcon } from 'lucide-react';

import { Alert, AlertDescription } from '@/components/ui/alert';

/** Shows the message a handler flashed as `status`, if there is one. */
export function StatusAlert() {
    const { status } = usePage().flash;

    if (typeof status !== 'string') {
        return null;
    }

    return (
        <Alert>
            <CircleCheckIcon />
            <AlertDescription>{status}</AlertDescription>
        </Alert>
    );
}
