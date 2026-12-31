import type { ReactNode } from 'react';

import { AvatarPicker } from '@/components/avatar-picker';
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

interface Props {
    open?: boolean;
    onOpenChange?: (open: boolean) => void;
    /** The button that opens the dialog, if something on screen does. */
    children?: ReactNode;
}

export function AvatarDialog({ children, ...dialog }: Props) {
    return (
        <Dialog {...dialog}>
            {children && <DialogTrigger asChild>{children}</DialogTrigger>}
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Choose your Avatar</DialogTitle>
                    <DialogDescription>It is the picture other Players see.</DialogDescription>
                </DialogHeader>
                <AvatarPicker />
                <DialogFooter>
                    <DialogClose asChild>
                        <Button>Done</Button>
                    </DialogClose>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}
