import { Form, Link } from '@inertiajs/react';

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
                    <div className="flex flex-col items-center gap-2 text-center">
                        <h1 className="text-2xl font-bold">Create your account</h1>
                        <p className="text-sm text-balance text-muted-foreground">
                            Keep your Nickname, stats and leaderboard places
                        </p>
                    </div>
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
                    <Field data-invalid={!!errors.password}>
                        <div className="grid grid-cols-2 gap-4">
                            <Field>
                                <FieldLabel htmlFor="password">Password</FieldLabel>
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    aria-invalid={!!errors.password}
                                />
                            </Field>
                            <Field>
                                <FieldLabel htmlFor="password_confirmation">Confirm Password</FieldLabel>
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
                            Create Account
                        </Button>
                    </Field>
                    <SocialButtons providers={providers} />
                    <FieldDescription className="text-center">
                        Already have an account? <Link href="/login">Log in</Link>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}
