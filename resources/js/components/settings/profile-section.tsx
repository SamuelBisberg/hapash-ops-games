import { DeleteAccount } from '@/components/settings/delete-account';
import { SettingsForm } from '@/components/settings/settings-form';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Separator } from '@/components/ui/separator';
import type { User } from '@/types/inertia';

export function ProfileSection({ user }: { user: User }) {
    return (
        <>
            <SettingsForm action="/settings/profile" method="patch" submitLabel="Save">
                {(errors) => (
                    <>
                        <Field data-invalid={!!errors.name}>
                            <FieldLabel htmlFor="profile-name">Nickname</FieldLabel>
                            <Input
                                id="profile-name"
                                name="name"
                                dir="auto"
                                autoComplete="nickname"
                                required
                                defaultValue={user.name}
                                aria-invalid={!!errors.name}
                            />
                            <FieldError>{errors.name}</FieldError>
                        </Field>
                        <Field data-invalid={!!errors.email}>
                            <FieldLabel htmlFor="profile-email">Email</FieldLabel>
                            <Input
                                id="profile-email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                required
                                defaultValue={user.email}
                                aria-invalid={!!errors.email}
                            />
                            <FieldDescription>Password reset links are sent here.</FieldDescription>
                            <FieldError>{errors.email}</FieldError>
                        </Field>
                    </>
                )}
            </SettingsForm>
            <Separator />
            <DeleteAccount user={user} />
        </>
    );
}
