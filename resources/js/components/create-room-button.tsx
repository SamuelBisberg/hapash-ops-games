import { PlusIcon } from 'lucide-react';

import { NicknameButton } from '@/components/nickname-button';
import type { Game } from '@/types/games';

export function CreateRoomButton({ game }: { game: Game }) {
    return (
        <NicknameButton
            url="/rooms"
            data={{ game: game.id }}
            title={`Create a ${game.name} Room`}
            errorField="game"
            icon={
                <PlusIcon
                    data-icon="inline-start"
                    className="motion-safe:transition-transform motion-safe:duration-300 motion-safe:group-hover/button:rotate-90"
                />
            }
        >
            Create Room
        </NicknameButton>
    );
}
