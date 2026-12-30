import { NicknameForm } from '@/components/nickname-form';
import AuthLayout from '@/layouts/auth-layout';

interface Props {
    nickname: string;
    email: string;
}

export default function Nickname(props: Props) {
    return <NicknameForm {...props} />;
}

Nickname.layout = AuthLayout;
