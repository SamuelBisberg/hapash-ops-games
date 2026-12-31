import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export function RoomCodeForm({ className }: { className?: string }) {
    return (
        <Form action="/room-entries" method="post" className={className}>
            {({ processing }) => (
                <div className="flex gap-2">
                    <Input
                        name="code"
                        aria-label="Room code"
                        placeholder="Room code"
                        autoComplete="off"
                        autoCapitalize="characters"
                        spellCheck={false}
                        required
                        className="uppercase placeholder:normal-case sm:w-32"
                    />
                    <Button type="submit" variant="secondary" disabled={processing}>
                        {processing && <Spinner data-icon="inline-start" />}
                        Join
                    </Button>
                </div>
            )}
        </Form>
    );
}
