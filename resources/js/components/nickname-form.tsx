import { Form, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export function NicknameForm({ nickname, email }: { nickname: string; email: string }) {
    return (
        <Form action="/register/social" method="post" disableWhileProcessing>
            {({ errors, processing }) => (
                <FieldGroup>
                    <div className="flex flex-col items-center gap-2 text-center">
                        <h1 className="text-2xl font-bold">Choose your Nickname</h1>
                        <p className="text-sm text-balance text-muted-foreground">
                            It&apos;s the name other Players see. Your account will use {email}
                        </p>
                    </div>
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
                            Create account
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
