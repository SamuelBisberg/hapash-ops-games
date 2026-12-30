import { Form, Link } from '@inertiajs/react';

import { AuthHeading } from '@/components/auth-heading';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export function NicknameForm({ nickname, email }: { nickname: string; email: string }) {
    return (
        <Form action="/register/social" method="post" disableWhileProcessing>
            {({ errors, processing }) => (
                <FieldGroup>
                    <AuthHeading title="Choose your Nickname">
                        It&apos;s the name other Players see. Your Account will use {email}
                    </AuthHeading>
                    <Field data-invalid={!!errors.name}>
                        <FieldLabel htmlFor="name">Nickname</FieldLabel>
                        <Input
                            id="name"
                            name="name"
                            dir="auto"
                            defaultValue={nickname}
                            autoComplete="nickname"
                            required
                            autoFocus
                            aria-invalid={!!errors.name}
                        />
                        <FieldError>{errors.name}</FieldError>
                    </Field>
                    <Field data-invalid={!!errors.email}>
                        <FieldError>{errors.email}</FieldError>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Create Account
                        </Button>
                    </Field>
                    <FieldDescription className="text-center">
                        Changed your mind? <Link href="/login">Back to log in</Link>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}
