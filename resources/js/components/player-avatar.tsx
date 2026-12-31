import { usePage } from '@inertiajs/react';

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';

interface Props {
    slug: string | null;
    nickname: string;
    className?: string;
}

export function PlayerAvatar({ slug, nickname, className }: Props) {
    const url = usePage().props.avatars.find((avatar) => avatar.slug === slug)?.url;

    return (
        <Avatar className={className}>
            {url && <AvatarImage src={url} alt="" />}
            <AvatarFallback>{initials(nickname)}</AvatarFallback>
        </Avatar>
    );
}

/** The first letter of the Nickname's first and last words, in any script. */
function initials(nickname: string) {
    const words = nickname.split(/\s+/);
    const ends = words.length > 1 ? [words[0], words[words.length - 1]] : words;

    return ends
        .map((word) => Array.from(word)[0])
        .join('')
        .toUpperCase();
}
