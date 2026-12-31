import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldDescription, FieldError, FieldGroup, FieldTitle } from '@/components/ui/field';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import type { Game } from '@/types/games';
import type { Penalty } from '@/types/rooms';

const penalties: Record<Penalty, { name: string; meaning: string }> = {
    lose: { name: 'Lose', meaning: 'A Player who runs out of time is out of the Match.' },
    none: { name: 'No penalty', meaning: 'Running out of time only costs the choice: the Match moves on.' },
};

interface Props {
    code: string;
    game: string;
    /** What the Host can switch the Room to. */
    games: Game[] | null;
    timeLimit: number;
    /** Those the Host can choose from. */
    timeLimits: number[];
    penalty: Penalty;
    /** True for the Host, between Matches. */
    editable: boolean;
}

/**
 * The Room's Game, time limit and penalty, which the Host picks. Everyone else sees the last
 * two here, and the Game at the top of the Lobby.
 */
export function MatchSettings({ code, game, games, timeLimit, timeLimits, penalty, editable }: Props) {
    const { errors } = usePage().props;
    const [saving, setSaving] = useState(false);
    const refusal = errors.game ?? errors.settings ?? errors.time_limit ?? errors.penalty;
    const visit = { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) };

    function save(change: { time_limit?: number; penalty?: Penalty }) {
        router.put(`/rooms/${code}/settings`, { time_limit: timeLimit, penalty, ...change }, visit);
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Match settings</CardTitle>
                <CardDescription>
                    {editable ? 'Changing these clears who is ready.' : 'The Host sets these between Matches.'}
                </CardDescription>
            </CardHeader>
            <CardContent>
                <FieldGroup>
                    {editable && games && (
                        <Field>
                            <FieldTitle id="game">Game</FieldTitle>
                            <ToggleGroup
                                type="single"
                                variant="outline"
                                className="flex-wrap"
                                aria-labelledby="game"
                                value={game}
                                disabled={saving}
                                onValueChange={(value) =>
                                    value && router.put(`/rooms/${code}/game`, { game: value }, visit)
                                }
                            >
                                {games.map(({ id, name }) => (
                                    <ToggleGroupItem key={id} value={id}>
                                        {name}
                                    </ToggleGroupItem>
                                ))}
                            </ToggleGroup>
                            <FieldDescription>
                                Switching puts the time limit and penalty back to the Game's usual ones.
                            </FieldDescription>
                        </Field>
                    )}
                    <Field>
                        <FieldTitle id="time-limit">Time limit</FieldTitle>
                        {editable ? (
                            <ToggleGroup
                                type="single"
                                variant="outline"
                                aria-labelledby="time-limit"
                                value={String(timeLimit)}
                                disabled={saving}
                                // Pressing the chosen one again gives an empty value, which changes nothing.
                                onValueChange={(value) => value && save({ time_limit: Number(value) })}
                            >
                                {timeLimits.map((seconds) => (
                                    <ToggleGroupItem key={seconds} value={String(seconds)}>
                                        {seconds} s
                                    </ToggleGroupItem>
                                ))}
                            </ToggleGroup>
                        ) : (
                            <p>{timeLimit} seconds</p>
                        )}
                    </Field>
                    <Field>
                        <FieldTitle id="penalty">Penalty</FieldTitle>
                        {editable ? (
                            <ToggleGroup
                                type="single"
                                variant="outline"
                                aria-labelledby="penalty"
                                value={penalty}
                                disabled={saving}
                                onValueChange={(value) => value && save({ penalty: value as Penalty })}
                            >
                                {Object.entries(penalties).map(([value, { name }]) => (
                                    <ToggleGroupItem key={value} value={value}>
                                        {name}
                                    </ToggleGroupItem>
                                ))}
                            </ToggleGroup>
                        ) : (
                            <p>{penalties[penalty].name}</p>
                        )}
                        <FieldDescription>{penalties[penalty].meaning}</FieldDescription>
                    </Field>
                    {refusal && <FieldError>{refusal}</FieldError>}
                </FieldGroup>
            </CardContent>
        </Card>
    );
}
