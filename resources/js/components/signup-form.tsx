import { Form, Link } from '@inertiajs/react';

import { AuthHeading } from '@/components/auth-heading';
import { PasswordFields } from '@/components/password-fields';
import { SocialButtons } from '@/components/social-buttons';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import type { SocialProvider } from '@/types/inertia';

export function SignupForm({ providers }: { providers: SocialProvider[] }) {
    return (
        <Form
            action="/register"
            method="post"
            disableWhileProcessing
            resetOnError={['password', 'password_confirmation']}
        >
            {({ errors, processing }) => (
                <FieldGroup>
                    <AuthHeading title="Create your Account">
                        Keep your Nickname, stats and leaderboard places
                    </AuthHeading>
                    <Field data-invalid={!!errors.name}>
                        <FieldLabel htmlFor="name">Nickname</FieldLabel>
                        <Input
                            id="name"
                            name="name"
                            dir="auto"
                            autoComplete="nickname"
                            required
                            autoFocus
                            aria-invalid={!!errors.name}
                        />
                        <FieldError>{errors.name}</FieldError>
                    </Field>
                    <Field data-invalid={!!errors.email}>
                        <FieldLabel htmlFor="email">Email</FieldLabel>
                        <Input
                            id="email"
                            name="email"
                            type="email"
                            placeholder="m@example.com"
                            autoComplete="email"
                            required
                            aria-invalid={!!errors.email}
                        />
                        <FieldError>{errors.email}</FieldError>
                    </Field>
                    <PasswordFields label="Password" error={errors.password} />
                    <Field>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Create Account
                        </Button>
                    </Field>
                    <SocialButtons providers={providers} />
                    <FieldDescription className="text-center">
                        Already have an Account? <Link href="/login">Log in</Link>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}
