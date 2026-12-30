import { LoginForm } from '@/components/login-form';
import AuthLayout from '@/layouts/auth-layout';
import type { SocialProvider } from '@/types/inertia';

export default function Login({ providers }: { providers: SocialProvider[] }) {
    return <LoginForm providers={providers} />;
}

Login.layout = AuthLayout;
