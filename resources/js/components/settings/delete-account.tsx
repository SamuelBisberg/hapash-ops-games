import { Form, usePage } from '@inertiajs/react';
import { useRef } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import type { User } from '@/types/inertia';

export function DeleteAccount({ user }: { user: User }) {
    const { has_password: hasPassword } = usePage().props.auth;
    const input = useRef<HTMLInputElement>(null);
    const confirmation = hasPassword
        ? ({ name: 'password', label: 'Password', type: 'password', autoComplete: 'current-password' } as const)
        : ({ name: 'nickname', label: 'Nickname', type: 'text', autoComplete: 'off' } as const);

    return (
        <section aria-labelledby="delete-account-heading" className="flex flex-col items-start gap-2">
            <h3 id="delete-account-heading" className="font-medium">
                Delete Account
            </h3>
            <p className="text-muted-foreground">Your Account is removed for good. This can't be undone.</p>
            <Dialog>
                <DialogTrigger asChild>
                    <Button variant="destructive">Delete Account</Button>
                </DialogTrigger>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Delete your Account?</DialogTitle>
                        <DialogDescription>
                            This can't be undone. Your Nickname and email become free for anyone to use.{' '}
                            {hasPassword ? (
                                'Enter your password to confirm.'
                            ) : (
                                <>
                                    Type your Nickname,{' '}
                                    <bdi className="font-medium whitespace-pre-wrap text-foreground">{user.name}</bdi>,
                                    to confirm.
                                </>
                            )}
                        </DialogDescription>
                    </DialogHeader>
                    {/* No disableWhileProcessing: an inert form drops the focus that onError gives back. */}
                    <Form
                        action="/settings/account"
                        method="delete"
                        // A mistyped Nickname stays, to be corrected...
                        resetOnError={hasPassword}
                        onError={() => input.current?.focus()}
                    >
                        {({ errors, processing }) => (
                            <FieldGroup>
                                <Field data-invalid={!!errors[confirmation.name]}>
                                    <FieldLabel htmlFor="delete-account-confirmation">{confirmation.label}</FieldLabel>
                                    <Input
                                        ref={input}
                                        id="delete-account-confirmation"
                                        name={confirmation.name}
                                        type={confirmation.type}
                                        autoComplete={confirmation.autoComplete}
                                        dir="auto"
                                        required
                                        aria-invalid={!!errors[confirmation.name]}
                                    />
                                    <FieldError>{errors[confirmation.name]}</FieldError>
                                </Field>
                                <DialogFooter>
                                    <DialogClose asChild>
                                        <Button type="button" variant="outline">
                                            Cancel
                                        </Button>
                                    </DialogClose>
                                    <Button type="submit" variant="destructive" disabled={processing}>
                                        {processing && <Spinner data-icon="inline-start" />}
                                        Delete Account
                                    </Button>
                                </DialogFooter>
                            </FieldGroup>
                        )}
                    </Form>
                </DialogContent>
            </Dialog>
        </section>
    );
}
