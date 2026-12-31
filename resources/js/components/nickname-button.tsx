import { useForm, usePage } from '@inertiajs/react';
import { type ComponentProps, type ReactNode, useState } from 'react';

import { NicknameField } from '@/components/nickname-field';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { FieldError, FieldGroup } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';

interface Props extends Pick<ComponentProps<typeof Button>, 'variant' | 'disabled'> {
    url: string;
    /** What is sent besides the Nickname. */
    data?: Record<string, string>;
    /** What the dialog that asks for a Nickname is headed. */
    title: string;
    /** Another field whose errors the dialog shows. */
    errorField?: string;
    /** Leads the button's label, and gives way to the spinner while sending. */
    icon?: ReactNode;
    children: string;
}

/** A button that posts a Player's Nickname, asking a Guest for one first if they haven't given it. */
export function NicknameButton({ url, data, title, errorField, variant, disabled, icon, children }: Props) {
    // An Account's Nickname, or the one a Guest last went by.
    const { nickname } = usePage<{ nickname: string }>().props;
    const [asking, setAsking] = useState(false);
    const form = useForm<Record<string, string>>({ ...data, nickname });
    const otherError = errorField ? form.errors[errorField] : undefined;

    // A refusal, such as of a Nickname an Account has taken since, is shown in the dialog.
    const send = () =>
        form.post(url, {
            onError: (errors) => setAsking(Boolean(errors.nickname || (errorField && errors[errorField]))),
        });

    return (
        <>
            <Button
                variant={variant}
                onClick={() => (nickname ? send() : setAsking(true))}
                disabled={disabled || form.processing}
            >
                {form.processing ? <Spinner data-icon="inline-start" /> : icon}
                {children}
            </Button>
            <Dialog open={asking} onOpenChange={setAsking}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{title}</DialogTitle>
                        <DialogDescription>Choose the Nickname other Players will see.</DialogDescription>
                    </DialogHeader>
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            send();
                        }}
                    >
                        <FieldGroup>
                            <NicknameField
                                value={form.data.nickname}
                                onChange={(event) => form.setData('nickname', event.target.value)}
                                error={form.errors.nickname}
                            />
                            <FieldError>{otherError}</FieldError>
                            <Button type="submit" disabled={form.processing}>
                                {form.processing && <Spinner data-icon="inline-start" />}
                                {children}
                            </Button>
                        </FieldGroup>
                    </form>
                </DialogContent>
            </Dialog>
        </>
    );
}
