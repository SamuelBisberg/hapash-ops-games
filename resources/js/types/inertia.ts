export interface Brand {
    name: string;
    emphasis: string;
    tagline: string;
    hebrew_tagline: string;
    auth_image: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            brand: Brand;
        };
    }
}
