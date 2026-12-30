import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

/** Returns what sends a choice in the Room's Match, one at a time, with the Turn or Round it was made in. */
export function useChoose(code: string, step: number) {
    const [choosing, setChoosing] = useState(false);

    return (choice: number) => {
        if (choosing) {
            return;
        }

        router.post(
            `/rooms/${code}/choices`,
            { choice, step },
            { preserveScroll: true, onStart: () => setChoosing(true), onFinish: () => setChoosing(false) },
        );
    };
}

/** Why the server refused the last choice. */
export function ChoiceRefusal() {
    const { choice: refusal } = usePage().props.errors;

    return (
        refusal && (
            <Alert variant="destructive">
                <AlertDescription>{refusal}</AlertDescription>
            </Alert>
        )
    );
}

/** The way off a result, which stays up until it is pressed. */
export function BackToLobby({ onClick }: { onClick: () => void }) {
    return <Button onClick={onClick}>Back to Lobby</Button>;
}
