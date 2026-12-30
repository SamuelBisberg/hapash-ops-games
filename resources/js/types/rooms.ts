/** What running out of time costs a Player. */
export type Penalty = 'lose' | 'none';

/** A Room's Match, as one of those who played in it sees it. */
export interface RoomMatch<Board> {
    id: number;
    game: string;
    board: Board;
    /** The Turn or Round being played, which a choice says it was made in. */
    step: number;
    /** How long the Turn or Round still has, or null once the Match is over. */
    seconds_left: number | null;
    finished: boolean;
    players: {
        seat: number;
        nickname: string;
        you: boolean;
        outcome: 'won' | 'lost' | 'draw' | null;
    }[];
}
