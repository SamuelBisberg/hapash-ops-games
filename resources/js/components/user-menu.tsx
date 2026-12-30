import { Link } from '@inertiajs/react';
import { LogOutIcon, SettingsIcon } from 'lucide-react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import type { User } from '@/types/inertia';

export function UserMenu({ user, onOpenSettings }: { user: User; onOpenSettings: () => void }) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" className="rounded-full" aria-label="Account menu">
                    <Avatar>
                        <AvatarFallback>{initials(user.name)}</AvatarFallback>
                    </Avatar>
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-56">
                <DropdownMenuLabel className="flex flex-col">
                    <span dir="auto" className="max-w-full self-start truncate text-sm text-foreground">
                        {user.name}
                    </span>
                    <span className="truncate font-normal">{user.email}</span>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                    <DropdownMenuItem onSelect={onOpenSettings}>
                        <SettingsIcon />
                        Settings
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                        <Link href="/logout" method="post" as="button" className="w-full">
                            <LogOutIcon />
                            Log out
                        </Link>
                    </DropdownMenuItem>
                </DropdownMenuGroup>
            </DropdownMenuContent>
        </DropdownMenu>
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
