import { usePage } from '@inertiajs/react';
import { SlidersHorizontalIcon } from 'lucide-react';
import { useState } from 'react';

import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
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
import { Slider } from '@/components/ui/slider';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { useIsMobile } from '@/hooks/use-mobile';
import { activeFilters, askHub, isNarrowed, unfiltered } from '@/lib/hub-query';
import type { HubQuery } from '@/types/games';

const types = [
    { value: 'any', label: 'Any' },
    { value: 'single-player', label: 'Single-player' },
    { value: 'multiplayer', label: 'Multiplayer' },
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

    const label = (
        <>
            Filters
            {active > 0 && (
                <Badge>
                    {active}
                    <span className="sr-only"> active</span>
                </Badge>
            )}
        </>
    );

    const reset = (
        <Button variant="ghost" disabled={!isNarrowed(query)} onClick={() => askHub({ ...query, ...unfiltered })}>
            Reset
        </Button>
    );

    if (phone) {
        return (
            <Drawer>
                <div className="flex flex-wrap items-center gap-2">
                    <DrawerTrigger asChild>
                        <Button variant="outline">
                            <SlidersHorizontalIcon data-icon="inline-start" />
                            {label}
                        </Button>
                    </DrawerTrigger>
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
        <Accordion type="single" collapsible>
            <AccordionItem value="filters">
                <div className="flex items-center gap-2">
                    <div className="min-w-0 flex-1">
                        <AccordionTrigger>
                            <span className="flex items-center gap-2">
                                <SlidersHorizontalIcon className="size-4" />
                                {label}
                            </span>
                        </AccordionTrigger>
                    </div>
                    <SortSelect query={query} />
                    {reset}
                </div>
                {/* h-auto: the measured height goes stale when the choices rewrap on a resize. */}
                <AccordionContent className="h-auto px-1 pt-2">
                    <Choices query={query} />
                </AccordionContent>
            </AccordionItem>
        </Accordion>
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
            <PlayersSlider query={query} />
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

const fewestPlayers = 1;
const mostPlayers = 15;

/** The list is asked for when a thumb is let go, not at every step of a drag. */
function PlayersSlider({ query }: { query: HubQuery }) {
    const [dragged, setDragged] = useState<number[] | null>(null);
    const [from, to] = dragged ?? [query.players_from || fewestPlayers, query.players_to || mostPlayers];

    let asked = from === to ? String(from) : `${from} to ${to}`;
    if (from === fewestPlayers && to === mostPlayers) {
        asked = 'Any';
    }

    return (
        <FieldSet className="max-w-sm">
            <FieldLegend variant="label">Number of Players: {asked}</FieldLegend>
            <Slider
                thumbLabels={['Fewest Players', 'Most Players']}
                min={fewestPlayers}
                max={mostPlayers}
                step={1}
                value={[from, to]}
                onValueChange={setDragged}
                onValueCommit={([from, to]) =>
                    askHub({
                        ...query,
                        players_from: from === fewestPlayers ? 0 : from,
                        players_to: to === mostPlayers ? 0 : to,
                    })
                }
                onLostPointerCapture={() => setDragged(null)}
                onKeyUp={() => setDragged(null)}
                // Keeps a drag along the slider from moving the phone's drawer.
                data-vaul-no-drag
            />
        </FieldSet>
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
