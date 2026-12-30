import { Form, Link, usePage } from '@inertiajs/react';

import { SocialButtons } from '@/components/social-buttons';
import { StatusAlert } from '@/components/status-alert';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import type { SocialProvider } from '@/types/inertia';

export function LoginForm({ providers }: { providers: SocialProvider[] }) {
    const { name } = usePage().props.brand;

    return (
        <Form action="/login" method="post" disableWhileProcessing resetOnError={['password']}>
            {({ errors, processing }) => (
                <FieldGroup>
                    <div className="flex flex-col items-center gap-2 text-center">
                        <h1 className="text-2xl font-bold">Welcome back</h1>
                        <p className="text-sm text-balance text-muted-foreground">Log in to your {name} account</p>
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
                    <Field data-invalid={!!errors.password}>
                        <div className="flex items-center">
                            <FieldLabel htmlFor="password">Password</FieldLabel>
                            <Link
                                href="/forgot-password"
                                className="ml-auto text-sm underline-offset-2 hover:underline"
                            >
                                Forgot your password?
                            </Link>
                        </div>
                        <Input
                            id="password"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            aria-invalid={!!errors.password}
                        />
                        <FieldError>{errors.password}</FieldError>
                    </Field>
                    <Field orientation="horizontal">
                        <Checkbox id="remember" name="remember" />
                        <FieldLabel htmlFor="remember" className="font-normal">
                            Remember me
                        </FieldLabel>
                    </Field>
                    <Field>
                        <Button type="submit" disabled={processing}>
                            {processing && <Spinner data-icon="inline-start" />}
                            Log in
                        </Button>
                    </Field>
                    <SocialButtons providers={providers} />
                    <FieldDescription className="text-center">
                        Don&apos;t have an account? <Link href="/register">Sign up</Link>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}
