import { Field, FieldLabel } from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';
import { setLiveView, useLiveView } from '@/hooks/use-live-view';

/** Hides or shows what is being played, and its results. */
export function LiveViewSwitch() {
    const shown = useLiveView();

    return (
        <Field orientation="horizontal" className="w-auto">
            <Switch id="live-view" checked={shown} onCheckedChange={setLiveView} />
            <FieldLabel htmlFor="live-view" className="whitespace-nowrap">
                Live Now
            </FieldLabel>
        </Field>
    );
}
