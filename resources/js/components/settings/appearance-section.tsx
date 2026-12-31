import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react';

import {
    Field,
    FieldContent,
    FieldDescription,
    FieldGroup,
    FieldLabel,
    FieldLegend,
    FieldSet,
} from '@/components/ui/field';
import { Switch } from '@/components/ui/switch';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { setAppearance, useAppearance, type Appearance } from '@/hooks/use-appearance';
import { setLiveNowShown, useLiveNowShown } from '@/hooks/use-live-now';

const choices: { value: Appearance; label: string; icon: typeof SunIcon }[] = [
    { value: 'light', label: 'Light', icon: SunIcon },
    { value: 'dark', label: 'Dark', icon: MoonIcon },
    { value: 'system', label: 'System', icon: MonitorIcon },
];

export function AppearanceSection() {
    const appearance = useAppearance();
    const showLive = useLiveNowShown();

    return (
        <FieldGroup>
            <FieldSet>
                <FieldLegend variant="label">Theme</FieldLegend>
                <ToggleGroup
                    type="single"
                    variant="outline"
                    aria-label="Theme"
                    value={appearance}
                    // Pressing the current choice again reports an empty value...
                    onValueChange={(value) => value && setAppearance(value as Appearance)}
                >
                    {choices.map((choice) => (
                        <ToggleGroupItem key={choice.value} value={choice.value}>
                            <choice.icon data-icon="inline-start" />
                            {choice.label}
                        </ToggleGroupItem>
                    ))}
                </ToggleGroup>
                <FieldDescription>
                    System follows your device. The choice is remembered in this browser.
                </FieldDescription>
            </FieldSet>
            <Field orientation="horizontal">
                <FieldContent>
                    <FieldLabel htmlFor="show-live-now">Live Now</FieldLabel>
                    <FieldDescription>
                        Show the Matches being played on the Hub. The choice is remembered in this browser.
                    </FieldDescription>
                </FieldContent>
                <Switch id="show-live-now" checked={showLive} onCheckedChange={setLiveNowShown} />
            </Field>
        </FieldGroup>
    );
}
