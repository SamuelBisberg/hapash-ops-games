import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import type { User } from '@/types/inertia';

/** Sets a first password, or changes the one there is. */
export function SecuritySection({ user }: { user: User }) {
    const { has_password: hasPassword } = usePage().props.auth;
    const [confirmation, setConfirmation] = useState('');

    return (
        <Form
            action="/settings/password"
            method="put"
            options={{ preserveScroll: true }}
            disableWhileProcessing
            resetOnSuccess
            resetOnError
            onStart={() => setConfirmation('')}
            onSuccess={({ flash }) => setConfirmation(typeof flash.status === 'string' ? flash.status : '')}
        >
            {({ errors, processing }) => (
                <FieldGroup>
                    {/* Tells a password manager whose password it is saving. */}
                    <input type="email" autoComplete="username" value={user.email} readOnly hidden />
                    {hasPassword ? (
                        <Field data-invalid={!!errors.current_password}>
                            <FieldLabel htmlFor="security-current-password">Current password</FieldLabel>
                            <Input
                                id="security-current-password"
                                name="current_password"
                                type="password"
                                autoComplete="current-password"
                                required
                                aria-invalid={!!errors.current_password}
                            />
                            <FieldError>{errors.current_password}</FieldError>
                        </Field>
                    ) : (
                        <FieldDescription>
                            Your Account has no password. Set one to log in with your email too.
                        </FieldDescription>
                    )}
                    <Field data-invalid={!!errors.password}>
                        <FieldLabel htmlFor="security-password">New password</FieldLabel>
                        <Input
                            id="security-password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            required
                            minLength={8}
                            aria-invalid={!!errors.password}
                        />
                        <FieldDescription>At least 8 characters. Your other devices are logged out.</FieldDescription>
                        <FieldError>{errors.password}</FieldError>
                    </Field>
                    <Field>
                        <FieldLabel htmlFor="security-password-confirmation">Confirm new password</FieldLabel>
                        <Input
                            id="security-password-confirmation"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                        />
                    </Field>
                    <Field orientation="horizontal">
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            {hasPassword ? 'Change password' : 'Set password'}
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
