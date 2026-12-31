import { usePage } from '@inertiajs/react';
import { SlidersHorizontalIcon } from 'lucide-react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
    Drawer,
    DrawerClose,
    DrawerContent,
    DrawerDescription,
    DrawerFooter,
    DrawerHeader,
    DrawerTitle,
    DrawerTrigger,
} from '@/components/ui/drawer';
import { FieldGroup, FieldLegend, FieldSet } from '@/components/ui/field';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { useIsMobile } from '@/hooks/use-mobile';
import { activeFilters, askHub, isNarrowed, unfiltered } from '@/lib/hub-query';
import type { HubQuery } from '@/types/games';

const types = [
    { value: 'any', label: 'Any' },
    { value: 'single-player', label: 'Single-player' },
    { value: 'multiplayer', label: 'Multiplayer' },
];

const playerCounts = [
    { value: '0', label: 'Any' },
    ...Array.from({ length: 15 }, (_, i) => ({ value: String(i + 1), label: String(i + 1) })),
];

const lengths = [
    { value: '0', label: 'Any' },
    { value: '2', label: 'Up to 2 min' },
    { value: '5', label: 'Up to 5 min' },
];

// A Select's item can't have an empty value, so Popular is named here and sent as ''.
const sorts = [
    { value: 'popular', label: 'Popular' },
    { value: 'newest', label: 'Newest' },
    { value: 'recent', label: 'Recently played' },
];

const shows = [
    { value: 'all', label: 'All Games' },
    { value: 'favorites', label: 'Favorites only' },
];

/** The row under the app bar, with the filters closed until they are asked for. */
export function HubFilters({ query }: { query: HubQuery }) {
    const phone = useIsMobile();
    const active = activeFilters(query);

    const button = (
        <Button variant="outline">
            <SlidersHorizontalIcon data-icon="inline-start" />
            Filters
            {active > 0 && (
                <Badge>
                    {active}
                    <span className="sr-only"> active</span>
                </Badge>
            )}
        </Button>
    );

    const reset = isNarrowed(query) && (
        <Button variant="ghost" onClick={() => askHub({ ...query, ...unfiltered })}>
            Reset
        </Button>
    );

    if (phone) {
        return (
            <Drawer>
                <div className="flex flex-wrap items-center gap-2">
                    <DrawerTrigger asChild>{button}</DrawerTrigger>
                    <SortSelect query={query} />
                    {reset}
                </div>
                <DrawerContent>
                    <DrawerHeader>
                        <DrawerTitle>Filters</DrawerTitle>
                        <DrawerDescription>Narrow down the Games.</DrawerDescription>
                    </DrawerHeader>
                    <div className="overflow-y-auto px-4">
                        <Choices query={query} />
                    </div>
                    <DrawerFooter>
                        <DrawerClose asChild>
                            <Button>Show Games</Button>
                        </DrawerClose>
                        {reset}
                    </DrawerFooter>
                </DrawerContent>
            </Drawer>
        );
    }

    return (
        <Collapsible className="flex flex-col gap-4">
            <div className="flex flex-wrap items-center gap-2">
                <CollapsibleTrigger asChild>{button}</CollapsibleTrigger>
                <SortSelect query={query} />
                {reset}
            </div>
            <CollapsibleContent>
                <Choices query={query} />
            </CollapsibleContent>
        </Collapsible>
    );
}

function SortSelect({ query }: { query: HubQuery }) {
    return (
        <Select
            value={query.sort || 'popular'}
            onValueChange={(value) => askHub({ ...query, sort: value === 'newest' || value === 'recent' ? value : '' })}
        >
            <SelectTrigger aria-label="Sort">
                <SelectValue />
            </SelectTrigger>
            <SelectContent position="popper">
                <SelectGroup>
                    {sorts.map((sort) => (
                        <SelectItem key={sort.value} value={sort.value}>
                            {sort.label}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    );
}

function Choices({ query }: { query: HubQuery }) {
    const { user } = usePage().props.auth;

    return (
        <FieldGroup>
            <Choice
                label="Type"
                options={types}
                value={query.type || 'any'}
                onChoose={(value) =>
                    askHub({
                        ...query,
                        type: value === 'single-player' || value === 'multiplayer' ? value : '',
                    })
                }
            />
            <Choice
                label="Number of Players"
                options={playerCounts}
                value={String(query.players)}
                onChoose={(value) => askHub({ ...query, players: Number(value) })}
            />
            <Choice
                label="Length"
                options={lengths}
                value={String(query.length)}
                onChoose={(value) => askHub({ ...query, length: Number(value) })}
            />
            {user && (
                <Choice
                    label="Favorites"
                    options={shows}
                    value={query.favorites ? 'favorites' : 'all'}
                    onChoose={(value) => askHub({ ...query, favorites: value === 'favorites' })}
                />
            )}
        </FieldGroup>
    );
}

interface ChoiceProps {
    label: string;
    options: { value: string; label: string }[];
    value: string;
    /** Given an empty string when the chosen option is pressed again, which means any. */
    onChoose: (value: string) => void;
}

function Choice({ label, options, value, onChoose }: ChoiceProps) {
    return (
        <FieldSet>
            <FieldLegend variant="label">{label}</FieldLegend>
            <ToggleGroup type="single" variant="outline" className="flex-wrap" value={value} onValueChange={onChoose}>
                {options.map((option) => (
                    <ToggleGroupItem key={option.value} value={option.value}>
                        {option.label}
                    </ToggleGroupItem>
                ))}
            </ToggleGroup>
        </FieldSet>
    );
}
