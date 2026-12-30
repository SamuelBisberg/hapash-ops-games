import { Form, usePage } from '@inertiajs/react';

import { AuthHeading } from '@/components/auth-heading';
import { PasswordFields } from '@/components/password-fields';
import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export function ResetPasswordForm({ token, email }: { token: string; email: string }) {
    const { name } = usePage().props.brand;

    return (
        <Form
            action="/reset-password"
            method="post"
            disableWhileProcessing
            resetOnError={['password', 'password_confirmation']}
        >
            {({ errors, processing }) => (
                <FieldGroup>
                    <AuthHeading title="Reset your password">Choose a new password for your {name} Account</AuthHeading>
                    <input type="hidden" name="token" value={token} />
                    <Field data-invalid={!!errors.email}>
                        <FieldLabel htmlFor="email">Email</FieldLabel>
                        <Input
                            id="email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            readOnly
                            defaultValue={email}
                            aria-invalid={!!errors.email}
                        />
                        <FieldError>{errors.email}</FieldError>
                    </Field>
                    <PasswordFields label="New password" error={errors.password} autoFocus />
                    <Field>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Reset password
                        </Button>
                    </Field>
                </FieldGroup>
            )}
        </Form>
    );
}
