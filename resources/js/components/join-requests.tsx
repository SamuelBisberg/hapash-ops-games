import { Form, usePage } from '@inertiajs/react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldError } from '@/components/ui/field';
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle } from '@/components/ui/item';
import { Spinner } from '@/components/ui/spinner';

interface Props {
    code: string;
    requests: { id: number; nickname: string }[];
    className?: string;
    /** Leaves out the card, for a list that sits inside one. */
    bare?: boolean;
}

/** The Join Requests the Host has yet to answer. Nobody else is sent any. */
export function JoinRequests({ code, requests, className, bare }: Props) {
    const { request: refusal } = usePage().props.errors;

    if (requests.length === 0) {
        return null;
    }

    const list = (
        <>
            <ItemGroup className="gap-1">
                {requests.map(({ id, nickname }) => (
                    <Item key={id} size="xs" role="listitem">
                        <ItemMedia>
                            <Avatar size="sm">
                                <AvatarFallback>{Array.from(nickname)[0]?.toUpperCase()}</AvatarFallback>
                            </Avatar>
                        </ItemMedia>
                        <ItemContent className="min-w-0">
                            <ItemTitle>
                                <bdi className="truncate">{nickname}</bdi>
                            </ItemTitle>
                        </ItemContent>
                        <ItemActions>
                            <Answer url={`/rooms/${code}/join-requests/${id}`} method="put" nickname={nickname}>
                                Accept
                            </Answer>
                            <Answer url={`/rooms/${code}/join-requests/${id}`} method="delete" nickname={nickname}>
                                Decline
                            </Answer>
                        </ItemActions>
                    </Item>
                ))}
            </ItemGroup>
            <FieldError>{refusal}</FieldError>
        </>
    );
    const help = 'Accept a Player to have them in from the next Match.';

    if (bare) {
        return (
            <Item variant="outline" role="region" aria-label="Join Requests">
                <ItemContent>
                    <ItemTitle>Join Requests</ItemTitle>
                    <ItemDescription>{help}</ItemDescription>
                </ItemContent>
                <div className="flex w-full flex-col gap-2">{list}</div>
            </Item>
        );
    }

    return (
        <Card size="sm" className={className} role="region" aria-label="Join Requests">
            <CardHeader>
                <CardTitle>Join Requests</CardTitle>
                <CardDescription>{help}</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-3">{list}</CardContent>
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
