import { router } from '@inertiajs/react';
import { REGEXP_ONLY_DIGITS_AND_CHARS } from 'input-otp';
import { DoorOpenIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { InputOTP, InputOTPGroup, InputOTPSlot } from '@/components/ui/input-otp';
import { Spinner } from '@/components/ui/spinner';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';

const length = 5;

export function JoinGame({ className }: { className?: string }) {
    return (
        <Dialog>
            <TooltipProvider>
                <Tooltip>
                    <TooltipTrigger asChild>
                        <DialogTrigger asChild>
                            <Button variant="secondary" size="icon" className={className} aria-label="Join game">
                                <DoorOpenIcon />
                            </Button>
                        </DialogTrigger>
                    </TooltipTrigger>
                    <TooltipContent side="bottom">Join game</TooltipContent>
                </Tooltip>
            </TooltipProvider>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Join game</DialogTitle>
                    <DialogDescription>Type the Room code.</DialogDescription>
                </DialogHeader>
                {/* Mounted anew each time the dialog opens, so that nothing is left over. */}
                <CodeEntry />
            </DialogContent>
        </Dialog>
    );
}

function CodeEntry() {
    const [code, setCode] = useState('');
    const [refusal, setRefusal] = useState<string>();
    const [joining, setJoining] = useState(false);

    const join = (entered: string) =>
        router.post(
            '/room-entries',
            { code: entered },
            {
                preserveScroll: true,
                onStart: () => setJoining(true),
                onFinish: () => setJoining(false),
                onError: (errors) => {
                    setRefusal(errors.code);
                    setCode('');
                },
            },
        );

    return (
        <div className="flex flex-col items-center gap-3">
            <InputOTP
                maxLength={length}
                pattern={REGEXP_ONLY_DIGITS_AND_CHARS}
                inputMode="text"
                autoCapitalize="characters"
                autoFocus
                aria-label="Room code"
                aria-invalid={!!refusal}
                disabled={joining}
                value={code}
                onChange={(value) => {
                    setCode(value.toUpperCase());
                    setRefusal(undefined);
                }}
                onComplete={(value: string) => join(value.toUpperCase())}
            >
                <InputOTPGroup>
                    {Array.from({ length }, (_, index) => (
                        <InputOTPSlot key={index} index={index} className="size-12 text-xl" />
                    ))}
                </InputOTPGroup>
            </InputOTP>
            {joining && <Spinner />}
            {refusal && (
                <p role="alert" className="text-sm text-destructive">
                    {refusal}
                </p>
            )}
        </div>
    );
}
