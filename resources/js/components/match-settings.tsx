import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldDescription, FieldError, FieldGroup, FieldTitle } from '@/components/ui/field';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import type { Penalty } from '@/types/rooms';

const timeLimits = [15, 30, 60];

const penalties: Record<Penalty, { name: string; meaning: string }> = {
    lose: { name: 'Lose', meaning: 'A Player who runs out of time is out of the Match.' },
    none: { name: 'No penalty', meaning: 'Running out of time only costs the choice: the Match moves on.' },
};

interface Props {
    code: string;
    timeLimit: number;
    penalty: Penalty;
    /** True for the Host, between Matches. */
    editable: boolean;
}

/** The time limit and its penalty, which the Host picks and everyone else sees. */
export function MatchSettings({ code, timeLimit, penalty, editable }: Props) {
    const { errors } = usePage().props;
    const [saving, setSaving] = useState(false);
    const refusal = errors.settings ?? errors.time_limit ?? errors.penalty;

    function save(change: { time_limit?: number; penalty?: Penalty }) {
        router.put(
            `/rooms/${code}/settings`,
            { time_limit: timeLimit, penalty, ...change },
            { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
        );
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
