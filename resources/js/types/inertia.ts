export interface Brand {
    name: string;
    emphasis: string;
    tagline: string;
    hebrew_tagline: string;
    auth_image: string;
}

export type SocialProvider = 'google' | 'github' | 'microsoft';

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
        };
    }
}
