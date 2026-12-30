import { SignupForm } from '@/components/signup-form';
import AuthLayout from '@/layouts/auth-layout';
import type { SocialProvider } from '@/types/inertia';

export default function Signup({ providers }: { providers: SocialProvider[] }) {
    return <SignupForm providers={providers} />;
}

Signup.layout = AuthLayout;
