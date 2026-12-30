import { router } from '@inertiajs/react';

import { Field, FieldLabel } from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';
import { setLiveView, useLiveView } from '@/hooks/use-live-view';

/** Hides or shows what is being played. */
export function LiveViewSwitch() {
    const shown = useLiveView();

    const change = (checked: boolean) => {
        setLiveView(checked);

        // What the page holds is as old as the switch has been off.
        if (checked) {
            router.reload({ only: ['live'] });
        }
    };

    return (
        <Field orientation="horizontal" className="w-auto">
            <Switch id="live-view" checked={shown} onCheckedChange={change} />
            <FieldLabel htmlFor="live-view" className="whitespace-nowrap">
                Live Now
            </FieldLabel>
        </Field>
    );
}
