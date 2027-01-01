package board

import "github.com/masterstruct/Eunoia/internal/random"

// just a random value
const zobristSeed uint64 = 16812629825545983742

var ZobristTable = NewZobrist(random.NewPRNG(zobristSeed))

type zobrist struct {
	piece     [12][64]uint64
	castling  [2][8]uint64
	enPassant [8]uint64
	stm       uint64
}

func NewZobrist(rng *random.PRNG) *zobrist {
	z := &zobrist{}
	for color := range NoColor {
		for pt := range PieceTypes {
			piece := NewPiece(PieceType(pt), Color(color))
			for sq := range NoSquare {
				z.piece[piece][sq] = rng.Next()
			}
		}
	}
	for color := range NoColor {
		for file := range 8 {
			z.castling[color][file] = rng.Next()
		}
	}
	for file := range 8 {
		z.enPassant[file] = rng.Next()
	}
	z.stm = rng.Next()
	return z
}

func (z *zobrist) PieceKey(p Piece, sq Square) uint64 {
	return z.piece[p][sq]
}

func (z *zobrist) CastlingKey(color Color, file File) uint64 {
	return z.castling[color][file]
}

func (z *zobrist) EnPassantKey(file File) uint64 {
	return z.enPassant[file]
}

func (z *zobrist) SideToMoveKey() uint64 {
	return z.stm
}

func (z *zobrist) ComputeHashes(pos *Position) uint64 {
	var hash uint64
	pos.PawnHash = 0
	pos.MinorHash = 0
	pos.MajorHash = 0
	pos.NonPawnHash = [2]uint64{}

	occ := pos.Occ()
	for !occ.IsEmpty() {
		sq := occ.PopLSB()
		piece := pos.PieceOn(sq)
		key := z.PieceKey(piece, sq)

		hash ^= key

		switch piece.Type() {
		case Pawn:
			pos.PawnHash ^= key
		case Knight, Bishop:
			pos.MinorHash ^= key
		case Rook, Queen:
			pos.MajorHash ^= key
		case King:
			pos.MinorHash ^= key
			pos.MajorHash ^= key
		}

		if piece.Type() != Pawn {
			pos.NonPawnHash[piece.Color()] ^= key
		}
	}

	for right, sq := range pos.Castling {
		if sq != NoSquare {
			color := Color(right / 2)
			hash ^= z.CastlingKey(color, sq.File())
		}
	}
	if pos.EnPassant != NoFile {
		hash ^= z.EnPassantKey(pos.EnPassant)
	}

	if pos.SideToMove == Black {
		hash ^= z.SideToMoveKey()
	}

	return hash
}
