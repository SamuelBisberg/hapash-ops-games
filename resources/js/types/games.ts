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

/** A Favorite as Settings lists it. */
export interface FavoriteGame {
    id: string;
    name: string;
}

/** What a Player asks of the Hub's list, as its query string holds it. */
export interface HubQuery {
    q: string;
    /** Empty for both. */
    type: '' | Game['section'];
    /** 0 when that end of the range is open. */
    players_from: number;
    players_to: number;
    /** The most minutes a Match may last, or 0 for any length. */
    length: number;
    /** Only the Player's Favorites. Always false for a Guest. */
    favorites: boolean;
    /** Empty for Popular. */
    sort: '' | 'newest' | 'recent';
}
