/** A Match on the Live Now list. */
export interface LiveMatch {
    /** The Room's ID, which asking to join it goes by. The list has no Room codes. */
    room: number;
    game: string;
    progress: string;
    players: {
        nickname: string;
        /** Their points if they lead the Match, or else their wins in the Room, or null to show neither. */
        score: number | null;
        leads: boolean;
    }[];
    full: boolean;
    /** What the Player is to the Room, or empty. */
    yours: 'member' | 'requested' | '';
}

/** A finished Match, as the Hub announces it. */
export interface MatchResult {
    id: number;
    /** The Nicknames of those `did` is about, or none if it is about the Match. */
    players: string[];
    /** The rest of the announcement, such as "won Tic-Tac-Toe". */
    did: string;
}
