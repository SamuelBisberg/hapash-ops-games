import type { ComponentProps } from 'react';

import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

/** The Nickname a Guest is asked for on the way into a Room. */
export function NicknameField({ error, ...input }: ComponentProps<typeof Input> & { error?: string }) {
    return (
        <Field data-invalid={!!error}>
            <FieldLabel htmlFor="nickname">Nickname</FieldLabel>
            <Input
                id="nickname"
                name="nickname"
                dir="auto"
                autoComplete="nickname"
                required
                autoFocus
                aria-invalid={!!error}
                {...input}
            />
            <FieldError>{error}</FieldError>
        </Field>
    );
}
