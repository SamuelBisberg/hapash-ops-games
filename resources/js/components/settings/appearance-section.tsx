import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react';

import { FieldDescription, FieldLegend, FieldSet } from '@/components/ui/field';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { setAppearance, useAppearance, type Appearance } from '@/hooks/use-appearance';

const choices: { value: Appearance; label: string; icon: typeof SunIcon }[] = [
    { value: 'light', label: 'Light', icon: SunIcon },
    { value: 'dark', label: 'Dark', icon: MoonIcon },
    { value: 'system', label: 'System', icon: MonitorIcon },
];

export function AppearanceSection() {
    const appearance = useAppearance();

    return (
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
            <FieldDescription>System follows your device. The choice is remembered in this browser.</FieldDescription>
        </FieldSet>
    );
}
