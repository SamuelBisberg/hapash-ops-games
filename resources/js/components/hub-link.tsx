import { Link } from '@inertiajs/react';
import { HouseIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';

export function HubLink() {
    return (
        <Button asChild variant="ghost" className="self-center">
            <Link href="/">
                <HouseIcon
                    data-icon="inline-start"
                    className="motion-safe:transition-transform motion-safe:group-hover/button:-translate-y-0.5"
                />
                Back to the Hub
            </Link>
        </Button>
    );
}
