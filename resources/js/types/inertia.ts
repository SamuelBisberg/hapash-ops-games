import type { FavoriteGame } from '@/types/games';

export interface Brand {
    name: string;
    emphasis: string;
    tagline: string;
    hebrew_tagline: string;
    auth_image: string;
}

export type SocialProvider = 'google' | 'github' | 'microsoft';

export interface Avatar {
    slug: string;
    collection: string;
    name: string;
    url: string;
}

/** Where the browser hears of changes. */
export interface SocketServer {
    key: string;
    host: string;
    port: number;
    scheme: 'http' | 'https';
}

/** The logged-in Player's Account. Its `name` is their Nickname. */
export interface User {
    id: number;
    name: string;
    email: string;
    avatar: string | null;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            brand: Brand;
            auth: { user: User | null; has_password: boolean };
            /** Null while sockets are off. */
            sockets: SocketServer | null;
            /** The slug of this Player's Avatar. */
            avatar: string | null;
            avatars: Avatar[];
            /** Only there once Settings has asked for it. */
            favorite_games?: FavoriteGame[];
        };
    }
}
