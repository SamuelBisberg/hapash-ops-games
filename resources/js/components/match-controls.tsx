import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { HubLink } from '@/components/hub-link';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

/** Sends one choice at a time, naming the Turn or Round, so that a late one doesn't count for the next. */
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

export function BackToLobby({ onClick }: { onClick: () => void }) {
    return (
        <div className="flex flex-col gap-2">
            <Button onClick={onClick}>Back to Lobby</Button>
            <HubLink />
        </div>
    );
}
