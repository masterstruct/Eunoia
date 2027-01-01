package board

type Bitboards struct {
	Pieces [6]Bitboard
	Colors [2]Bitboard
}

type Position struct {
	Bitboards
	Board [64]Piece

	Hash,
	PawnHash,
	MinorHash,
	MajorHash uint64
	NonPawnHash [2]uint64

	Threats  Bitboard
	Checkers Bitboard
	Pinned   [2]Bitboard

	Ply           uint16
	HalfmoveClock uint8
	EnPassant     File
	KingSq        [2]Square
	Castling      Castling
	SideToMove    Color
	Chess960      bool
}

func (pos *Position) Us() Bitboard {
	return pos.Colors[pos.SideToMove]
}

func (pos *Position) Them() Bitboard {
	return pos.Colors[pos.SideToMove.Opponent()]
}

func (pos *Position) Our(pt PieceType) Bitboard {
	return pos.Pieces[pt] & pos.Us()
}

func (pos *Position) Their(pt PieceType) Bitboard {
	return pos.Pieces[pt] & pos.Them()
}

func (pos *Position) Pawns(c Color) Bitboard {
	return pos.Pieces[Pawn] & pos.Colors[c]
}

func (pos *Position) Knights(c Color) Bitboard {
	return pos.Pieces[Knight] & pos.Colors[c]
}

func (pos *Position) Bishops(c Color) Bitboard {
	return pos.Pieces[Bishop] & pos.Colors[c]
}

func (pos *Position) Rooks(c Color) Bitboard {
	return pos.Pieces[Rook] & pos.Colors[c]
}

func (pos *Position) Queens(c Color) Bitboard {
	return pos.Pieces[Queen] & pos.Colors[c]
}

func (pos *Position) Occ() Bitboard {
	return pos.Colors[White] | pos.Colors[Black]
}

func (pos *Position) PieceBB(piece Piece) Bitboard {
	return pos.Pieces[piece.Type()] & pos.Colors[piece.Color()]
}

func (pos *Position) PlacePiece(piece Piece, sq Square) {
	pos.Pieces[piece.Type()].SetBit(sq)
	pos.Colors[piece.Color()].SetBit(sq)
	pos.Board[sq] = piece
}

func (pos *Position) RemovePiece(sq Square) {
	piece := pos.PieceOn(sq)
	if piece != NoPiece {
		pos.Pieces[piece.Type()].ClearBit(sq)
		pos.Colors[piece.Color()].ClearBit(sq)
		pos.Board[sq] = NoPiece
	}
}

func (pos *Position) PieceOn(sq Square) Piece {
	return pos.Board[sq]
}

func (pos *Position) setEnPassant(file File) {
	// clear old en passant file
	if pos.EnPassant != NoFile {
		pos.Hash ^= ZobristTable.EnPassantKey(pos.EnPassant)
	}
	// set new one
	pos.EnPassant = file
	if file != NoFile {
		pos.Hash ^= ZobristTable.EnPassantKey(file)
	}
}

func (pos *Position) EnPassantSq() Square {
	if pos.EnPassant == NoFile {
		return NoSquare
	}

	rank := Rank3
	if pos.SideToMove == White {
		rank = Rank6
	}
	return NewSquare(pos.EnPassant, rank)
}

func (pos *Position) HasNonPawns() bool {
	return !(pos.Us() &^ (pos.Pieces[King] | pos.Pieces[Pawn])).IsEmpty()
}

func newBoard() [64]Piece {
	var board [64]Piece
	for sq := range board {
		board[sq] = NoPiece
	}
	return board
}

func NewPosition() Position {
	pos := Position{
		SideToMove:    White,
		Castling:      noCastling,
		EnPassant:     NoFile,
		HalfmoveClock: 0,
		Ply:           0,
		Hash:          69420,
		KingSq:        [2]Square{NoSquare, NoSquare},
		Chess960:      IsChess960(),
	}
	pos.Board = newBoard()
	return pos
}
