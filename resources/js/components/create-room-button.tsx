import { useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { NicknameField } from '@/components/nickname-field';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { FieldError, FieldGroup } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';
import type { Game } from '@/types/games';

/** Opens a Room for a Game, asking a Guest for a Nickname first if they haven't given one. */
export function CreateRoomButton({ game }: { game: Game }) {
    // An Account's Nickname, or the one a Guest last went by.
    const { nickname } = usePage<{ nickname: string }>().props;
    const [asking, setAsking] = useState(false);
    const form = useForm({ game: game.id, nickname });

    // A refusal, such as of a Nickname an Account has taken since, is shown in the dialog.
    const create = () => form.post('/rooms', { onError: () => setAsking(true) });

    return (
        <>
            <Button onClick={() => (nickname ? create() : setAsking(true))} disabled={form.processing}>
                {form.processing && <Spinner data-icon="inline-start" />}
                Create Room
            </Button>
            <Dialog open={asking} onOpenChange={setAsking}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Create a {game.name} Room</DialogTitle>
                        <DialogDescription>Choose the Nickname other Players will see.</DialogDescription>
                    </DialogHeader>
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            create();
                        }}
                    >
                        <FieldGroup>
                            <NicknameField
                                value={form.data.nickname}
                                onChange={(event) => form.setData('nickname', event.target.value)}
                                error={form.errors.nickname}
                            />
                            <FieldError>{form.errors.game}</FieldError>
                            <Button type="submit" disabled={form.processing}>
                                {form.processing && <Spinner data-icon="inline-start" />}
                                Create Room
                            </Button>
                        </FieldGroup>
                    </form>
                </DialogContent>
            </Dialog>
        </>
    );
}
