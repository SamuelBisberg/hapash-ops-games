import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Field, FieldContent, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';

interface Props {
    code: string;
    listed: boolean;
    /** True for the Host, who alone hides the Room. */
    editable: boolean;
}

/** Whether the Hub's Live Now list shows the Room. */
export function ListingSwitch({ code, listed, editable }: Props) {
    const { errors } = usePage().props;
    const [sending, setSending] = useState(false);

    const change = (checked: boolean) =>
        router.visit(`/rooms/${code}/listing`, {
            method: checked ? 'post' : 'delete',
            preserveScroll: true,
            // Or the Room forgets which result the Player has gone back to the Lobby from.
            preserveState: true,
            onStart: () => setSending(true),
            onFinish: () => setSending(false),
        });

    return (
        <Field orientation="horizontal" data-disabled={!editable}>
            <FieldContent>
                <FieldLabel htmlFor="listed">Show on Live Now</FieldLabel>
                <FieldDescription>Players on the Hub can see its Matches and ask to join.</FieldDescription>
                <FieldError>{errors.listing}</FieldError>
            </FieldContent>
            <Switch id="listed" checked={listed} disabled={!editable || sending} onCheckedChange={change} />
        </Field>
    );
}
