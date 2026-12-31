import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Carousel, CarouselContent, CarouselItem, CarouselNext, CarouselPrevious } from '@/components/ui/carousel';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';

const collections = [
    { id: 'cats', name: 'Cats' },
    { id: 'dogs', name: 'Dogs' },
    { id: 'wild', name: 'Wild animals' },
];

/** Choosing a picture saves it at once. */
export function AvatarPicker() {
    const { avatar, avatars, errors } = usePage().props;
    const current = avatars.find((other) => other.slug === avatar);
    const [collection, setCollection] = useState(current?.collection ?? collections[0].id);
    const shown = avatars.filter((other) => other.collection === collection);
    const chosenAt = shown.findIndex((other) => other.slug === avatar);

    return (
        <div className="flex min-w-0 flex-col items-center gap-4">
            <ToggleGroup
                type="single"
                variant="outline"
                size="sm"
                aria-label="Collection"
                value={collection}
                // Pressing the current choice again reports an empty value...
                onValueChange={(value) => value && setCollection(value)}
            >
                {collections.map(({ id, name }) => (
                    <ToggleGroupItem key={id} value={id}>
                        {name}
                    </ToggleGroupItem>
                ))}
            </ToggleGroup>
            {/* The arrows sit outside the pictures, so room is left for them. */}
            <div className="w-full px-12">
                <Carousel key={collection} opts={{ align: 'center', startIndex: Math.max(chosenAt, 0) }}>
                    <CarouselContent>
                        {shown.map((picture) => (
                            <CarouselItem key={picture.slug} className="basis-1/3 py-1">
                                <Button
                                    variant="ghost"
                                    className="aspect-square h-auto w-full rounded-full p-1 aria-pressed:ring-3 aria-pressed:ring-primary"
                                    aria-label={picture.name}
                                    aria-pressed={picture.slug === avatar}
                                    onClick={() =>
                                        router.put('/avatar', { avatar: picture.slug }, { preserveScroll: true })
                                    }
                                >
                                    <img
                                        src={picture.url}
                                        alt=""
                                        loading="lazy"
                                        className="size-full rounded-full object-cover"
                                    />
                                </Button>
                            </CarouselItem>
                        ))}
                    </CarouselContent>
                    <CarouselPrevious />
                    <CarouselNext />
                </Carousel>
            </div>
            {errors.avatar && <p className="text-sm text-destructive">{errors.avatar}</p>}
        </div>
    );
}
