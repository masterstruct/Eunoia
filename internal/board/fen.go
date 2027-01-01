package board

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	StartingFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	KiwipeteFEN = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
)

var (
	errInvalidFieldCount     = errors.New("fen: expected 4 to 6 space-separated fields (piece placement, side to move, castling, en passant, [halfmove clock], [fullmove number])")
	errInvalidRankCount      = errors.New("fen: piece placement must have exactly 8 ranks separated by '/'")
	errInvalidPieceChar      = errors.New("fen: piece placement contains an unrecognized character")
	errInvalidRankDigit      = errors.New("fen: empty-square digit must be between 1 and 8")
	errInvalidRankLength     = errors.New("fen: each rank must total exactly 8 squares")
	errInvalidSideToMove     = errors.New("fen: side to move must be 'w' or 'b'")
	errInvalidEnPassantRank  = errors.New("fen: en passant rank does not match side to move")
	errInvalidHalfmoveClock  = errors.New("fen: halfmove clock must be a non-negative integer between 0 and 100")
	errInvalidFullmoveNumber = errors.New("fen: fullmove number must be a positive integer starting from 1")
	errInvalidKingCount      = errors.New("fen: each side must have exactly one king")
)

func ParseFEN(fen string) (Position, error) {
	splits := strings.Fields(fen)
	n := len(splits)
	pos := NewPosition()

	if n < 4 || n > 6 {
		return pos, fmt.Errorf("%w: %q", errInvalidFieldCount, fen)
	}

	ranks := strings.Split(splits[0], "/")
	if len(ranks) != 8 {
		return pos, fmt.Errorf("%w: %q", errInvalidRankCount, fen)
	}
	for _, r := range ranks {
		if len(r) > 8 {
			return pos, fmt.Errorf("%w: %q", errInvalidRankLength, fen)
		}
	}

	rank := Rank8

	for _, r := range ranks {
		file := FileA
		for _, char := range r {
			if char >= '0' && char <= '9' {
				skip := File(char - '0')
				if skip < 1 || skip > 8 {
					return pos, fmt.Errorf("%w: %q", errInvalidRankDigit, fen)
				}
				file += skip
				continue
			}

			pt := ParsePieceType(byte(char))
			color := White
			if pt != NoPieceType {
				// char is a chess piece
				if char&0x20 != 0 {
					// lowercase => Black
					color = Black
				}

				// place piece on the board
				pos.PlacePiece(NewPiece(pt, color), NewSquare(file, rank))

				file += 1
				continue
			}
			// character isn't a number or a valid piece
			return pos, fmt.Errorf("%w: %q", errInvalidPieceChar, fen)
		}
		if file-1 != FileH {
			return pos, fmt.Errorf("%w: %q", errInvalidRankLength, fen)
		}
		rank -= 1
	}

	// side to move
	stm := ParseColor(splits[1][0])
	if stm == NoColor {
		return pos, fmt.Errorf("%w: %q", errInvalidSideToMove, fen)
	}
	pos.SideToMove = stm

	// king count
	whiteKingBB := pos.PieceBB(WhiteKing)
	blackKingBB := pos.PieceBB(BlackKing)
	if whiteKingBB.CountBits() != 1 || blackKingBB.CountBits() != 1 {
		return pos, fmt.Errorf("%w: %q", errInvalidKingCount, fen)
	}

	// king squares
	pos.KingSq[Black] = blackKingBB.LSB()
	pos.KingSq[White] = whiteKingBB.LSB()

	// castling rights
	rights, err := ParseCastlingRights(splits[2], pos.KingSq[White], pos.KingSq[Black], pos.Rooks(White), pos.Rooks(Black))
	if err != nil {
		return pos, fmt.Errorf("%w: %q", err, fen)
	}
	pos.Castling = rights

	// en passant
	sq, err := ParseSquare(splits[3])
	if err != nil {
		return pos, fmt.Errorf("%w: %q", err, fen)
	}
	pos.EnPassant = NoFile
	if sq != NoSquare {
		expected := Rank3
		if pos.SideToMove == White {
			expected = Rank6
		}
		if sq.Rank() != expected {
			return pos, fmt.Errorf("%w: %q", errInvalidEnPassantRank, fen)
		}
		pos.EnPassant = sq.File()
	}

	// halfmove clock
	if n >= 5 {
		halfMove, err := strconv.Atoi(splits[4])
		if err != nil || halfMove < 0 || halfMove > 100 {
			return pos, fmt.Errorf("%w: %q", errInvalidHalfmoveClock, fen)
		}
		pos.HalfmoveClock = uint8(halfMove)
	}

	// fullmove counter
	if n >= 6 {
		fullmoves, err := strconv.Atoi(splits[5])
		if err != nil || fullmoves <= 0 || fullmoves > 10000 {
			return pos, fmt.Errorf("%w: %q", errInvalidFullmoveNumber, fen)
		}
		pos.Ply = FullmovesToPly(uint16(fullmoves), pos.SideToMove)
	}

	pos.Hash = ZobristTable.ComputeHashes(&pos)
	pos.Threats = pos.calculateThreats(pos.SideToMove)
	pos.Checkers = pos.calculateCheckers(pos.SideToMove)
	pos.Pinned = pos.calculateBothPinned()

	pos.Chess960 = IsChess960()

	return pos, nil
}

func (pos *Position) FEN() string {
	var sb strings.Builder
	var rankBB Bitboard
	var skip int

	occ := pos.Occ()

	for rank := Rank8; rank >= Rank1; rank-- {
		rankBB = occ & rank.Bits()
		if rankBB.IsEmpty() {
			// skip empty rank
			sb.WriteString("8")
			if rank != Rank1 {
				sb.WriteByte('/')
			}
			skip = 0
			continue
		}

		for file := FileA; file <= FileH; file++ {
			sq := NewSquare(file, rank)

			if !occ.IsBitSet(sq) {
				skip++
				continue
			}
			if skip > 0 {
				sb.WriteByte(byte('0' + skip))
				skip = 0
			}

			sb.WriteByte(pos.PieceOn(sq).String())
		}

		// reached end of rank
		if skip > 0 {
			sb.WriteByte(byte('0' + skip))
			skip = 0
		}
		if rank != Rank1 {
			sb.WriteByte('/')
		}
	}

	sb.WriteByte(' ')
	sb.WriteString(pos.SideToMove.String())
	sb.WriteByte(' ')
	sb.WriteString(pos.Castling.String(pos.Chess960))
	sb.WriteByte(' ')
	sb.WriteString(pos.EnPassantSq().String())
	sb.WriteByte(' ')
	sb.WriteString(strconv.Itoa(int(pos.HalfmoveClock)))
	sb.WriteByte(' ')
	fullmoves, _ := PlyToFullmoves(pos.Ply)
	sb.WriteString(strconv.Itoa(int(fullmoves)))
	return sb.String()
}

func PlyToFullmoves(ply uint16) (fullmoves uint16, stm Color) {
	if ply%2 == 0 {
		return ply/2 + 1, White
	}
	return (ply-1)/2 + 1, Black
}

func FullmovesToPly(fullmoves uint16, stm Color) uint16 {
	if fullmoves == 0 {
		return 0
	}
	if stm == White {
		return (fullmoves - 1) * 2
	}
	return (fullmoves-1)*2 + 1
}

func StartingPosition() Position {
	pos, _ := ParseFEN(StartingFEN)
	return pos
}
