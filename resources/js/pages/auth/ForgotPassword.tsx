import { ForgotPasswordForm } from '@/components/forgot-password-form';
import AuthLayout from '@/layouts/auth-layout';

export default function ForgotPassword() {
    return <ForgotPasswordForm />;
}

ForgotPassword.layout = AuthLayout;
