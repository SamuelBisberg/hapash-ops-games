import { Form, usePage } from '@inertiajs/react';

import { NicknameField } from '@/components/nickname-field';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldError, FieldGroup } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { Game } from '@/types/games';

interface Props {
    code: string;
    game: Game;
    /** An Account's Nickname, or the one a Guest last went by. */
    nickname: string;
}

export default function Join({ code, game, nickname }: Props) {
    const { auth, errors } = usePage().props;

    return (
        <Card className="mx-auto w-full max-w-sm">
            <CardHeader>
                <CardTitle>Join the {game.name} Room</CardTitle>
                <CardDescription>
                    Room code <span className="font-mono">{code}</span>
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form action={`/rooms/${code}/players`} method="post" disableWhileProcessing>
                    {({ processing }) => (
                        <FieldGroup>
                            {auth.user ? (
                                <>
                                    <p>
                                        You&apos;ll join as <bdi className="font-medium">{nickname}</bdi>.
                                    </p>
                                    <FieldError>{errors.nickname}</FieldError>
                                </>
                            ) : (
                                <NicknameField defaultValue={nickname} error={errors.nickname} />
                            )}
                            <Button type="submit" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Join Room
                            </Button>
                        </FieldGroup>
                    )}
                </Form>
            </CardContent>
        </Card>
    );
}

Join.layout = AppLayout;
