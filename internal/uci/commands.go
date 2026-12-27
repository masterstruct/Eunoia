package uci

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/masterstruct/Eunoia/internal/board"
)

// position [fen <fenstring> | startpos] [moves <move1> ... <movei>]
func (e *Engine) handlePosition(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uci: position requires arguments")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	var rest []string

	switch args[0] {
	case "startpos":
		e.pos = board.StartingPosition()
		rest = args[1:]

	case "fen":
		end := len(args)
		for i := 1; i < len(args); i++ {
			if args[i] == "moves" {
				end = i
				break
			}
		}

		pos, err := board.ParseFEN(strings.Join(args[1:end], " "))
		if err != nil {
			return fmt.Errorf("uci: %w", err)
		}
		e.pos = pos
		rest = args[end:]

	default:
		return fmt.Errorf("uci: unknown position type %q", args[0])
	}

	e.gameHistory.SetGamePosition(e.pos.Hash)

	if len(rest) == 0 {
		return nil
	}
	if rest[0] != "moves" {
		return fmt.Errorf("uci: expected \"moves\", got %q", rest[0])
	}

	p, hashes, err := applyMoves(&e.pos, rest[1:])
	if err != nil {
		return err
	}
	e.pos = p
	e.gameHistory.AppendGame(hashes...)
	return nil
}

func applyMoves(pos *board.Position, moves []string) (board.Position, []uint64, error) {
	newPos := *pos
	hashes := make([]uint64, 0, len(moves))

	for _, move := range moves {
		success := false
		n := len(move)
		if n < 4 || n > 5 {
			return *pos, nil, fmt.Errorf("uci: illegal move %q", move)
		}

		var movelist board.Movelist
		from, err := board.ParseSquare(move[:2])
		if err != nil {
			return *pos, nil, fmt.Errorf("uci: failed to parse move %q", move)
		}
		if newPos.PieceOn(from) == board.NoPiece {
			return *pos, nil, fmt.Errorf("uci: illegal move %q", move)
		}
		to, err := board.ParseSquare(move[2:4])
		if err != nil {
			return *pos, nil, fmt.Errorf("uci: failed to parse move %q", move)
		}

		board.GenerateLegalMoves(&newPos, &movelist, board.All)

		for i := range movelist.Len {
			m := movelist.Moves[i].Move
			if matchesUCIMove(m, from, to, move) {
				newPos.Make(m)
				hashes = append(hashes, newPos.Hash)
				success = true
				break
			}
		}
		if !success {
			return *pos, nil, fmt.Errorf("uci: illegal or unknown move %q", move)
		}
	}
	return newPos, hashes, nil
}

func matchesUCIMove(move board.Move, from, to board.Square, text string) bool {
	if move.From() != from {
		return false
	}

	expectedTo := move.To()
	if move.IsCastle() && !board.IsChess960() {
		expectedTo = board.FischerRandomToStandardCastling(move)
	}
	if expectedTo != to {
		return false
	}

	if len(text) == 4 {
		return !move.IsPromo()
	}
	if !move.IsPromo() {
		return false
	}
	return move.Promo().String() == text[4]
}

func (e *Engine) handleSetOption(args []string) {
	n := len(args)
	if n < 2 || args[0] != "name" {
		return
	}

	end := n
	valueStart := -1
	for i := 1; i < n; i++ {
		if args[i] == "value" {
			end = i
			valueStart = i + 1
			break
		}
	}
	name := strings.Join(args[1:end], " ")

	value := ""
	if valueStart >= 0 && valueStart < n {
		value = strings.Join(args[valueStart:], " ")
	}

	switch name {
	case "Threads":
		threads, err := strconv.Atoi(value)
		if err == nil {
			e.setThreads(threads)
		}

	case "UCI_Chess960":
		chess960 := value == "true"
		board.SetChess960(chess960)
		e.mu.Lock()
		e.pos.Chess960 = chess960
		e.mu.Unlock()

	case "Hash":
		mib, err := strconv.Atoi(value)
		if err == nil && mib > 0 {
			e.mu.Lock()
			e.threads[0].TT().Resize(uint(mib))
			e.mu.Unlock()
		}

	case "Clear Hash":
		e.mu.Lock()
		e.threads[0].TT().Clear()
		e.mu.Unlock()

	case "Move Overhead":
		ms, err := strconv.Atoi(value)
		if err == nil {
			e.mu.Lock()
			e.threads[0].UpdateMoveOverhead(ms)
			e.mu.Unlock()
		}
	}
}
