import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

export function PasswordFields({ label, error, autoFocus }: { label: string; error?: string; autoFocus?: boolean }) {
    return (
        <Field data-invalid={!!error}>
            <div className="grid grid-cols-2 gap-4">
                <Field>
                    <FieldLabel htmlFor="password">{label}</FieldLabel>
                    <Input
                        id="password"
                        name="password"
                        type="password"
                        autoComplete="new-password"
                        required
                        minLength={8}
                        autoFocus={autoFocus}
                        aria-invalid={!!error}
                    />
                </Field>
                <Field>
                    <FieldLabel htmlFor="password_confirmation">Confirm password</FieldLabel>
                    <Input
                        id="password_confirmation"
                        name="password_confirmation"
                        type="password"
                        autoComplete="new-password"
                        required
                        minLength={8}
                        aria-invalid={!!error}
                    />
                </Field>
            </div>
            <FieldDescription>Must be at least 8 characters long.</FieldDescription>
            <FieldError>{error}</FieldError>
        </Field>
    );
}
