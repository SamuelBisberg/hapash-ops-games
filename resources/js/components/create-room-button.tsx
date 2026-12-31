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
            icon={<PlusIcon data-icon="inline-start" />}
        >
            Create Room
        </NicknameButton>
    );
}
