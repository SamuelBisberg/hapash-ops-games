import { Form, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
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
                    <div className="flex flex-col items-center gap-2 text-center">
                        <h1 className="text-2xl font-bold">Reset your password</h1>
                        <p className="text-sm text-balance text-muted-foreground">
                            Choose a new password for your {name} account
                        </p>
                    </div>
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
                    <Field data-invalid={!!errors.password}>
                        <div className="grid grid-cols-2 gap-4">
                            <Field>
                                <FieldLabel htmlFor="password">New password</FieldLabel>
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    autoFocus
                                    aria-invalid={!!errors.password}
                                />
                            </Field>
                            <Field>
                                <FieldLabel htmlFor="password_confirmation">Confirm password</FieldLabel>
                                <Input
                                    id="password_confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    aria-invalid={!!errors.password}
                                />
                            </Field>
                        </div>
                        <FieldDescription>Must be at least 8 characters long.</FieldDescription>
                        <FieldError>{errors.password}</FieldError>
                    </Field>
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
