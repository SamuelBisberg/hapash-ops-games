import { ResetPasswordForm } from '@/components/reset-password-form';
import AuthLayout from '@/layouts/auth-layout';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return <ResetPasswordForm token={token} email={email} />;
}

ResetPassword.layout = AuthLayout;
