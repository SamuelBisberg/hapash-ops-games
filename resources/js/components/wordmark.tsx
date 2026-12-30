import { usePage } from '@inertiajs/react';

export function Wordmark() {
    const { name, emphasis } = usePage().props.brand;

    return (
        <span className="font-heading text-base tracking-tight">
            {name.slice(0, name.length - emphasis.length)}
            <strong className="font-bold">{emphasis}</strong>
        </span>
    );
}
