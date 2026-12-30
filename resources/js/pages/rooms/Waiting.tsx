import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { useUpdates } from '@/hooks/use-updates';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';

type Props = {
    /** Where the Room's screens hear that it has changed. */
    channel: string;
    game: Game;
    request: { id: number; nickname: string };
} & ({ code: string; room?: never } | { code?: never; room: number }); // One who asked from the Live Now list isn't told the code, and is sent the Room's ID instead.

/** The wait for the Host to answer a Join Request. */
export default function Waiting({ channel, code, room, game, request }: Props) {
    // Keeps checking in from a background tab, so that the request doesn't lapse.
    // The Host can switch the Game once the Match is over, so that is checked too.
    useUpdates(channel, { only: ['game', 'request'] }, 1500);

    return (
        <Card className="mx-auto w-full max-w-sm">
            <CardHeader>
                <CardTitle>Waiting for the Host</CardTitle>
                <CardDescription>
                    A Match is being played in this {game.name} Room. If the Host accepts, you're in from the next one.
                </CardDescription>
            </CardHeader>
            <CardContent role="status" className="flex items-center gap-3">
                <Spinner />
                <p>
                    You asked to join as <bdi className="font-medium">{request.nickname}</bdi>.
                </p>
            </CardContent>
            <CardFooter>
                <Form
                    action={code ? `/rooms/${code}/players/${request.id}` : `/live/${room}/join-request`}
                    method="delete"
                    className="w-full"
                >
                    {({ processing }) => (
                        <Button type="submit" variant="outline" className="w-full" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Cancel request
                        </Button>
                    )}
                </Form>
            </CardFooter>
        </Card>
    );
}

Waiting.layout = AppLayout;
