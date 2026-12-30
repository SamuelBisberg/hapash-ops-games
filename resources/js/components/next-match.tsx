import { Form, usePage } from '@inertiajs/react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

interface Props {
    code: string;
    /** True while a Match is being played. */
    playing: boolean;
    me: { host: boolean; ready: boolean; plays: boolean };
    /** Why the Host can't start yet, or null. */
    startRefusal: string | null;
}

/** What a Player in the Lobby does about the next Match: the Host starts it, the others say they're ready. */
export function NextMatch({ code, playing, me, startRefusal }: Props) {
    const { errors } = usePage().props;

    if (playing) {
        return <Note>A Match is being played. Wait here for the next one.</Note>;
    }

    if (me.host) {
        const refusal = startRefusal ?? errors.start;

        return (
            <div className="flex flex-col gap-2">
                <Action url={`/rooms/${code}/matches`} disabled={startRefusal !== null}>
                    Start Match
                </Action>
                {refusal && <p className="text-center text-sm text-muted-foreground">{refusal}</p>}
            </div>
        );
    }

    if (!me.plays) {
        return <Note>You aren't picked to play the next Match, so you wait for a later one.</Note>;
    }

    return (
        <div className="flex flex-col gap-2">
            <Action url={`/rooms/${code}/ready`} method={me.ready ? 'delete' : 'post'} outline={me.ready}>
                {me.ready ? 'Not ready' : "I'm ready"}
            </Action>
            {errors.ready && <p className="text-center text-sm text-destructive">{errors.ready}</p>}
        </div>
    );
}

function Note({ children }: { children: string }) {
    return (
        <Alert>
            <AlertDescription>{children}</AlertDescription>
        </Alert>
    );
}

interface ActionProps {
    url: string;
    method?: 'post' | 'delete';
    outline?: boolean;
    disabled?: boolean;
    children: string;
}

function Action({ url, method = 'post', outline, disabled, children }: ActionProps) {
    return (
        <Form action={url} method={method} options={{ preserveScroll: true }}>
            {({ processing }) => (
                <Button
                    type="submit"
                    variant={outline ? 'outline' : 'default'}
                    className="w-full"
                    disabled={disabled || processing}
                >
                    {processing && <Spinner data-icon="inline-start" />}
                    {children}
                </Button>
            )}
        </Form>
    );
}
