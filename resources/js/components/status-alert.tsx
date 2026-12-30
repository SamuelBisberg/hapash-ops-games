import { usePage } from '@inertiajs/react';
import { CircleAlertIcon, CircleCheckIcon } from 'lucide-react';

import { Alert, AlertDescription } from '@/components/ui/alert';

/** Shows the message a handler flashed as `status`, or as `error` for a refusal, if there is one. */
export function StatusAlert() {
    const { status, error } = usePage().flash;

    if (typeof error === 'string') {
        return (
            <Alert variant="destructive">
                <CircleAlertIcon />
                <AlertDescription>{error}</AlertDescription>
            </Alert>
        );
    }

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
