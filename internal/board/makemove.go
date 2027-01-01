package board

func (pos *Position) Make(move Move) {
	stm := pos.SideToMove
	nstm := stm.Opponent()
	from, to := move.From(), move.To()
	piece := pos.PieceOn(from)
	pieceType := piece.Type()
	victim := pos.PieceOn(to)
	flag := move.Flag()

	pos.Ply++
	pos.HalfmoveClock++
	pos.setEnPassant(NoFile)

	if pieceType == Pawn || flag&flagCapture != 0 {
		pos.HalfmoveClock = 0
	}

	switch flag {
	case flagNormal:
		pos.removeCastlingRight(stm, from)

		pos.toggleSquare(from, piece, stm)
		pos.toggleSquare(to, piece, stm)
		pos.Board[from] = NoPiece
		pos.Board[to] = piece

	case flagDoublePush:
		pos.toggleSquare(from, piece, stm)
		pos.toggleSquare(to, piece, stm)
		pos.Board[from] = NoPiece
		pos.Board[to] = piece

		targetRank := Rank3
		if nstm == White {
			targetRank = Rank6
		}
		target := NewSquare(to.File(), targetRank)
		attackers := pos.Pawns(nstm) & PawnAttacks[stm][target]
		if !attackers.IsEmpty() && !pos.Occ().IsBitSet(target) {
			pos.setEnPassant(to.File())
		}

	case flagCapture:
		pos.removeCastlingRight(stm, from)
		pos.removeCastlingRight(nstm, to)

		pos.toggleSquare(from, piece, stm)
		pos.toggleSquare(to, victim, nstm)
		pos.toggleSquare(to, piece, stm)

		pos.Board[from] = NoPiece
		pos.Board[to] = piece

	case flagEnPassant:
		capturedSq := NewSquare(to.File(), from.Rank())
		capturedPawn := NewPiece(Pawn, nstm)

		pos.toggleSquare(from, piece, stm)
		pos.toggleSquare(to, piece, stm)
		pos.toggleSquare(capturedSq, capturedPawn, nstm)

		pos.Board[from] = NoPiece
		pos.Board[to] = piece
		pos.Board[capturedSq] = NoPiece

	case flagCastleQueenside, flagCastleKingside:
		kingTo, rookTo := castleTargets(stm, flag == flagCastleKingside)
		rook := NewPiece(Rook, stm)

		pos.toggleSquare(to, rook, stm)
		pos.toggleSquare(rookTo, rook, stm)
		pos.toggleSquare(from, piece, stm)
		pos.toggleSquare(kingTo, piece, stm)

		pos.Board[to] = NoPiece
		pos.Board[from] = NoPiece
		pos.Board[rookTo] = rook
		pos.Board[kingTo] = piece
		pos.removeCastlingRight(stm, from)
		pos.KingSq[stm] = kingTo
	}

	if move.IsPromo() {
		promo := NewPiece(move.Promo(), stm)

		pos.toggleSquare(from, piece, stm)
		if victim != NoPiece {
			pos.removeCastlingRight(nstm, to)
			pos.toggleSquare(to, victim, nstm)
		}

		pos.toggleSquare(to, promo, stm)
		pos.Board[from] = NoPiece
		pos.Board[to] = promo
	}

	if pieceType == King && !move.IsCastle() {
		pos.KingSq[stm] = to
	}

	pos.SideToMove = pos.SideToMove.Opponent()
	pos.Hash ^= ZobristTable.stm

	pos.Threats = pos.calculateThreats(nstm)
	pos.Checkers = pos.calculateCheckers(nstm)
	pos.Pinned = pos.calculateBothPinned()
}

func (pos *Position) MakeNullMove() {
	pos.setEnPassant(NoFile)

	pos.SideToMove = pos.SideToMove.Opponent()
	pos.Hash ^= ZobristTable.SideToMoveKey()
	pos.Ply++

	pos.Threats = pos.calculateThreats(pos.SideToMove)
	pos.Checkers = pos.calculateCheckers(pos.SideToMove)
}

func (pos *Position) toggleSquare(sq Square, piece Piece, color Color) {
	pt := piece.Type()
	pos.Pieces[pt].ToggleBit(sq)
	pos.Colors[color].ToggleBit(sq)

	key := ZobristTable.PieceKey(piece, sq)
	pos.Hash ^= key

	switch pt {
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

	if pt != Pawn {
		pos.NonPawnHash[color] ^= key
	}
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
