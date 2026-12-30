import { Form, usePage } from '@inertiajs/react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldError } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';

interface Props {
    code: string;
    requests: { id: number; nickname: string }[];
    className?: string;
}

/** The Join Requests the Host has yet to answer. Nobody else is sent any. */
export function JoinRequests({ code, requests, className }: Props) {
    const { request: refusal } = usePage().props.errors;

    if (requests.length === 0) {
        return null;
    }

    return (
        <Card size="sm" className={className} role="region" aria-label="Join Requests">
            <CardHeader>
                <CardTitle>Join Requests</CardTitle>
                <CardDescription>Accept a Player to have them in from the next Match.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
                <ul className="flex flex-col gap-3">
                    {requests.map(({ id, nickname }) => (
                        <li key={id} className="flex items-center gap-2">
                            <Avatar size="sm">
                                <AvatarFallback>{Array.from(nickname)[0]?.toUpperCase()}</AvatarFallback>
                            </Avatar>
                            <bdi className="min-w-0 flex-1 truncate">{nickname}</bdi>
                            <Answer url={`/rooms/${code}/join-requests/${id}`} method="put" nickname={nickname}>
                                Accept
                            </Answer>
                            <Answer url={`/rooms/${code}/join-requests/${id}`} method="delete" nickname={nickname}>
                                Decline
                            </Answer>
                        </li>
                    ))}
                </ul>
                <FieldError>{refusal}</FieldError>
            </CardContent>
        </Card>
    );
}

interface AnswerProps {
    url: string;
    method: 'put' | 'delete';
    nickname: string;
    children: string;
}

function Answer({ url, method, nickname, children }: AnswerProps) {
    return (
        <Form action={url} method={method} options={{ preserveScroll: true }}>
            {({ processing }) => (
                <Button
                    type="submit"
                    size="sm"
                    variant={method === 'put' ? 'default' : 'outline'}
                    disabled={processing}
                    aria-label={`${children} ${nickname}`}
                >
                    {processing && <Spinner data-icon="inline-start" />}
                    {children}
                </Button>
            )}
        </Form>
    );
}
