export interface Game {
    id: string;
    name: string;
    section: 'single-player' | 'multiplayer';
    min_players: number;
    max_players: number;
    /** How long a Match lasts, or 0 while that isn't known. */
    minutes: number;
    /** False for a Game that is announced but can't be opened yet. */
    playable: boolean;
}

/** A Game as its card on the Hub shows it. */
export interface HubGame extends Game {
    description: string;
    requires_sockets: boolean;
    /** Null for a Game with no picture. */
    picture_url: string | null;
}
