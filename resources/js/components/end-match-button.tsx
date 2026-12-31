import { Form } from '@inertiajs/react';
import { SquareIcon } from 'lucide-react';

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

/** Ends the running Match, with no winner. */
export function EndMatchButton({ action }: { action: string }) {
    return (
        <Dialog>
            <DialogTrigger asChild>
                <Button variant="outline" className="self-center">
                    <SquareIcon data-icon="inline-start" />
                    End Match
                </Button>
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>End this Match?</DialogTitle>
                    <DialogDescription>Nobody wins, and the Match can&apos;t be picked up again.</DialogDescription>
                </DialogHeader>
                <Form action={action} method="delete">
                    {({ processing, errors }) => (
                        <>
                            {errors.end && <p className="mb-2 text-sm text-destructive">{errors.end}</p>}
                            <DialogFooter>
                                <DialogClose asChild>
                                    <Button type="button" variant="outline">
                                        Cancel
                                    </Button>
                                </DialogClose>
                                <Button type="submit" variant="destructive" disabled={processing}>
                                    {processing && <Spinner data-icon="inline-start" />}
                                    End Match
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
