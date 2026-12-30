import { Form, Link, usePage } from '@inertiajs/react';

import { StatusAlert } from '@/components/status-alert';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export function ForgotPasswordForm() {
    const { name } = usePage().props.brand;

    return (
        <Form action="/forgot-password" method="post" disableWhileProcessing>
            {({ errors, processing }) => (
                <FieldGroup>
                    <div className="flex flex-col items-center gap-2 text-center">
                        <h1 className="text-2xl font-bold">Forgot your password?</h1>
                        <p className="text-sm text-balance text-muted-foreground">
                            We&apos;ll email you a link to reset your {name} password
                        </p>
                    </div>
                    <StatusAlert />
                    <Field data-invalid={!!errors.email}>
                        <FieldLabel htmlFor="email">Email</FieldLabel>
                        <Input
                            id="email"
                            name="email"
                            type="email"
                            placeholder="m@example.com"
                            autoComplete="email"
                            required
                            autoFocus
                            aria-invalid={!!errors.email}
                        />
                        <FieldError>{errors.email}</FieldError>
                    </Field>
                    <Field>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Email reset link
                        </Button>
                    </Field>
                    <FieldDescription className="text-center">
                        Remembered it? <Link href="/login">Log in</Link>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}
