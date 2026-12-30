import { Link } from '@inertiajs/react';

import { AuthHeading } from '@/components/auth-heading';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldGroup } from '@/components/ui/field';
import AuthLayout from '@/layouts/auth-layout';

export default function ResetLinkInvalid() {
    return (
        <FieldGroup className="h-full justify-center">
            <AuthHeading title="This link is invalid">
                A reset link works once, for 60 minutes. Request a new one to carry on.
            </AuthHeading>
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
