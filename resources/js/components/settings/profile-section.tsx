import { Form } from '@inertiajs/react';
import { useState } from 'react';

import { DeleteAccount } from '@/components/settings/delete-account';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Separator } from '@/components/ui/separator';
import { Spinner } from '@/components/ui/spinner';
import type { User } from '@/types/inertia';

export function ProfileSection({ user }: { user: User }) {
    const [confirmation, setConfirmation] = useState('');

    return (
        <>
            <Form
                action="/settings/profile"
                method="patch"
                options={{ preserveScroll: true }}
                disableWhileProcessing
                onStart={() => setConfirmation('')}
                onSuccess={({ flash }) => setConfirmation(typeof flash.status === 'string' ? flash.status : '')}
            >
                {({ errors, processing }) => (
                    <FieldGroup>
                        <Field data-invalid={!!errors.name}>
                            <FieldLabel htmlFor="profile-name">Nickname</FieldLabel>
                            <Input
                                id="profile-name"
                                name="name"
                                dir="auto"
                                autoComplete="nickname"
                                required
                                defaultValue={user.name}
                                aria-invalid={!!errors.name}
                            />
                            <FieldError>{errors.name}</FieldError>
                        </Field>
                        <Field data-invalid={!!errors.email}>
                            <FieldLabel htmlFor="profile-email">Email</FieldLabel>
                            <Input
                                id="profile-email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                required
                                defaultValue={user.email}
                                aria-invalid={!!errors.email}
                            />
                            <FieldDescription>Password reset links are sent here.</FieldDescription>
                            <FieldError>{errors.email}</FieldError>
                        </Field>
                        <Field orientation="horizontal">
                            <Button type="submit" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Save
                            </Button>
                            <p role="status" className="text-muted-foreground">
                                {confirmation}
                            </p>
                        </Field>
                    </FieldGroup>
                )}
            </Form>
            <Separator />
            <DeleteAccount user={user} />
        </>
    );
}
