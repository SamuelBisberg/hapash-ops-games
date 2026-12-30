import { Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldGroup } from '@/components/ui/field';
import AuthLayout from '@/layouts/auth-layout';

export default function ResetLinkInvalid() {
    return (
        <FieldGroup className="h-full justify-center">
            <div className="flex flex-col items-center gap-2 text-center">
                <h1 className="text-2xl font-bold">This link is invalid</h1>
                <p className="text-sm text-balance text-muted-foreground">
                    A reset link works once, for 60 minutes. Request a new one to carry on.
                </p>
            </div>
            <Field>
                <Button asChild>
                    <Link href="/forgot-password">Request a new link</Link>
                </Button>
            </Field>
            <FieldDescription className="text-center">
                Remembered it? <Link href="/login">Log in</Link>
            </FieldDescription>
        </FieldGroup>
    );
}

ResetLinkInvalid.layout = AuthLayout;
