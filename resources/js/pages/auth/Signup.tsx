import { SignupForm } from '@/components/signup-form';
import AuthLayout from '@/layouts/auth-layout';

export default function Signup() {
    return <SignupForm />;
}

Signup.layout = AuthLayout;
