import { Form } from '@inertiajs/react';
import { UserXIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Spinner } from '@/components/ui/spinner';

interface Props {
    code: string;
    player: { id: number; nickname: string };
    /** True when they are in the Match being played, which removing them loses them. */
    losesTheMatch: boolean;
}

/** The Host's way to put a Player out of the Room, which they are asked to confirm. */
export function RemovePlayerButton({ code, player, losesTheMatch }: Props) {
    return (
        <Dialog>
            <DialogTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label={`Remove ${player.nickname}`}>
                    <UserXIcon />
                </Button>
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>
                        Remove <bdi>{player.nickname}</bdi>?
                    </DialogTitle>
                    <DialogDescription>
                        {losesTheMatch && 'They lose the Match. '}They won&apos;t be able to come back to this Room.
                    </DialogDescription>
                </DialogHeader>
                <Form action={`/rooms/${code}/players/${player.id}`} method="delete" options={{ preserveScroll: true }}>
                    {({ processing }) => (
                        <DialogFooter>
                            <DialogClose asChild>
                                <Button type="button" variant="outline">
                                    Cancel
                                </Button>
                            </DialogClose>
                            <Button type="submit" variant="destructive" disabled={processing}>
                                {processing && <Spinner data-icon="inline-start" />}
                                Remove
                            </Button>
                        </DialogFooter>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
