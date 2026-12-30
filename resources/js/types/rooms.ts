/** A Room's Match, as one of those who played in it sees it. */
export interface RoomMatch<Board> {
    id: number;
    game: string;
    board: Board;
    finished: boolean;
    players: {
        seat: number;
        nickname: string;
        you: boolean;
        outcome: 'won' | 'lost' | 'draw' | null;
    }[];
}
