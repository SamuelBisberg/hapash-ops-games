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

export interface HubGame extends Game {
    description: string;
    requires_sockets: boolean;
    /** Matches ever started, by anyone. */
    times_played: number;
    /** Null for a Game with no picture. */
    picture_url: string | null;
}

export interface HubGames {
    data: HubGame[];
    current_page: number;
    /** Null when no page follows that one. */
    next_page_url: string | null;
}

export interface FavoriteGame {
    id: string;
    name: string;
}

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
