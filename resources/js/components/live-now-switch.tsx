import { Field, FieldLabel } from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';
import { setLiveNowShown, useLiveNowShown } from '@/hooks/use-live-now';

/** Hides or shows what is being played, and its results. */
export function LiveNowSwitch() {
    const shown = useLiveNowShown();

    return (
        <Field orientation="horizontal" className="w-auto">
            <Switch id="show-live-now" checked={shown} onCheckedChange={setLiveNowShown} />
            <FieldLabel htmlFor="show-live-now" className="whitespace-nowrap">
                Live Now
            </FieldLabel>
        </Field>
    );
}
