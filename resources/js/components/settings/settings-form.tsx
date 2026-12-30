import type { FormComponentProps, FormComponentSlotProps } from '@inertiajs/core';
import { Form } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { Field, FieldGroup } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';

type SettingsFormProps = Pick<FormComponentProps, 'action' | 'method' | 'resetOnSuccess' | 'resetOnError'> & {
    submitLabel: string;
    children: (errors: FormComponentSlotProps['errors']) => ReactNode;
};

/** A form of the settings dialog, which confirms a save beside its own button. */
export function SettingsForm({ submitLabel, children, ...form }: SettingsFormProps) {
    // Kept here, so that it doesn't show up in another section.
    const [confirmation, setConfirmation] = useState('');

    return (
        <Form
            {...form}
            options={{ preserveScroll: true }}
            disableWhileProcessing
            onStart={() => setConfirmation('')}
            onSuccess={({ flash }) => setConfirmation(typeof flash.status === 'string' ? flash.status : '')}
        >
            {({ errors, processing }) => (
                <FieldGroup>
                    {children(errors)}
                    <Field orientation="horizontal">
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            {submitLabel}
                        </Button>
                        <p role="status" className="text-muted-foreground">
                            {confirmation}
                        </p>
                    </Field>
                </FieldGroup>
            )}
        </Form>
    );
}
