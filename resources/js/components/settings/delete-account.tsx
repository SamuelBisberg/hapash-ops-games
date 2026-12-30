import { Form } from '@inertiajs/react';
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

export function DeleteAccount() {
    const password = useRef<HTMLInputElement>(null);

    return (
        <section aria-labelledby="delete-account-heading" className="flex flex-col items-start gap-2">
            <h3 id="delete-account-heading" className="font-medium">
                Delete account
            </h3>
            <p className="text-muted-foreground">Your Account is removed for good. This can't be undone.</p>
            <Dialog>
                <DialogTrigger asChild>
                    <Button variant="destructive">Delete account</Button>
                </DialogTrigger>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Delete your Account?</DialogTitle>
                        <DialogDescription>
                            This can't be undone. Your Nickname and email become free for anyone to use. Enter your
                            password to confirm.
                        </DialogDescription>
                    </DialogHeader>
                    <Form
                        action="/settings/account"
                        method="delete"
                        resetOnError
                        onError={() => password.current?.focus()}
                    >
                        {({ errors, processing }) => (
                            <FieldGroup>
                                <Field data-invalid={!!errors.password}>
                                    <FieldLabel htmlFor="delete-account-password">Password</FieldLabel>
                                    <Input
                                        ref={password}
                                        id="delete-account-password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                        aria-invalid={!!errors.password}
                                    />
                                    <FieldError>{errors.password}</FieldError>
                                </Field>
                                <DialogFooter>
                                    <DialogClose asChild>
                                        <Button type="button" variant="outline">
                                            Cancel
                                        </Button>
                                    </DialogClose>
                                    <Button type="submit" variant="destructive" disabled={processing}>
                                        {processing && <Spinner data-icon="inline-start" />}
                                        Delete account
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
