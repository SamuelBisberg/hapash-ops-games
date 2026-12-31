import { usePage } from '@inertiajs/react';
import { SearchIcon, XIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { askHub, onHubReset } from '@/lib/hub-query';
import type { HubQuery } from '@/types/games';

const pause = 300;

export function GameSearch({ className }: { className?: string }) {
    const { query } = usePage<{ query: HubQuery }>().props;
    const [text, setText] = useState(query.q);
    const [asked, setAsked] = useState(query.q);
    const [listed, setListed] = useState(query.q);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    const input = useRef<HTMLInputElement>(null);
    // The pause outlives the render it began in, and the filters may change during it.
    const latest = useRef(query);

    useEffect(() => {
        latest.current = query;
    }, [query]);

    useEffect(() => () => clearTimeout(timer.current), []);

    useEffect(
        () =>
            onHubReset(() => {
                clearTimeout(timer.current);
                setText('');
                setAsked('');
            }),
        [],
    );

    // The search changed by other means, such as a visit to the Hub anew: what is typed follows it.
    if (query.q !== listed) {
        setListed(query.q);
        if (query.q !== asked.trim()) {
            setAsked(query.q);
            setText(query.q);
        }
    }

    const ask = (q: string) => {
        setAsked(q);
        askHub({ ...latest.current, q });
    };

    const type = (q: string) => {
        setText(q);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => ask(q), pause);
    };

    const clear = () => {
        setText('');
        clearTimeout(timer.current);
        ask('');
        input.current?.focus();
    };

    return (
        <InputGroup className={className}>
            <InputGroupAddon>
                <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput
                ref={input}
                type="search"
                aria-label="Search Games"
                placeholder="Search Games"
                className="[&::-webkit-search-cancel-button]:hidden"
                value={text}
                onChange={(event) => type(event.target.value)}
            />
            {text !== '' && (
                <InputGroupAddon align="inline-end">
                    <InputGroupButton size="icon-xs" aria-label="Clear search" onClick={clear}>
                        <XIcon />
                    </InputGroupButton>
                </InputGroupAddon>
            )}
        </InputGroup>
    );
}
