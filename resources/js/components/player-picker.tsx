import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Card, CardContent } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Field,
    FieldDescription,
    FieldError,
    FieldGroup,
    FieldLabel,
    FieldLegend,
    FieldSet,
} from '@/components/ui/field';
import type { Game } from '@/types/games';

interface Props {
    code: string;
    game: Game;
    players: { id: number; nickname: string; plays: boolean }[];
}

/** The Host's choice of who plays the next Match, for a Room with more Players than the Game takes. */
export function PlayerPicker({ code, game, players }: Props) {
    const { errors } = usePage().props;
    const [saving, setSaving] = useState(false);
    const picked = players.filter((player) => player.plays).map((player) => player.id);
    const full = picked.length >= game.max_players;

    function save(ids: number[]) {
        router.put(
            `/rooms/${code}/picks`,
            { players: ids },
            { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
        );
    }

    return (
        <Card>
            <CardContent>
                <FieldSet>
                    <FieldLegend>Who plays</FieldLegend>
                    <FieldDescription>
                        {game.name} takes {game.max_players} Players, and those who have waited longest are picked for
                        you. To swap, untick one first.
                    </FieldDescription>
                    <FieldGroup data-slot="checkbox-group">
                        {players.map((player) => {
                            const disabled = saving || (full && !player.plays);

                            return (
                                <Field key={player.id} orientation="horizontal" data-disabled={disabled}>
                                    <Checkbox
                                        id={`plays-${player.id}`}
                                        checked={player.plays}
                                        disabled={disabled}
                                        onCheckedChange={(checked) =>
                                            save(
                                                checked === true
                                                    ? [...picked, player.id]
                                                    : picked.filter((id) => id !== player.id),
                                            )
                                        }
                                    />
                                    <FieldLabel htmlFor={`plays-${player.id}`} className="min-w-0 font-normal">
                                        <bdi className="truncate">{player.nickname}</bdi>
                                    </FieldLabel>
                                </Field>
                            );
                        })}
                    </FieldGroup>
                    {errors.pick && <FieldError>{errors.pick}</FieldError>}
                </FieldSet>
            </CardContent>
        </Card>
    );
}
