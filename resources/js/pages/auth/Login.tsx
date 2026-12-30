import { LoginForm } from '@/components/login-form';
import AuthLayout from '@/layouts/auth-layout';

export default function Login() {
    return <LoginForm />;
}

Login.layout = AuthLayout;
