import { Form } from '@inertiajs/react';
import { LogOutIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export function LeaveRoomButton({ code, playerId }: { code: string; playerId: number }) {
    return (
        <Form action={`/rooms/${code}/players/${playerId}`} method="delete" className="self-center">
            {({ processing }) => (
                <Button type="submit" variant="ghost" disabled={processing}>
                    {processing ? <Spinner data-icon="inline-start" /> : <LogOutIcon data-icon="inline-start" />}
                    Leave Room
                </Button>
            )}
        </Form>
    );
}
