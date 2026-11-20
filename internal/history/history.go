package history

import "github.com/masterstruct/Eunoia/internal/board"

const (
	maxHistory = 16384
)

type History struct {
	Quiet quietHistory
	noisy noisyHistory
	cont  ContHist
}

func (h *History) Clear() {
	clear(h.Quiet[:])
	clear(h.noisy[:])
	clear(h.cont[:])
}

func (h *History) ScoreQuiet(pos *board.Position, move board.Move, indices ContIndices) int32 {
	return h.Quiet.Get(pos.SideToMove, move.From(), move.To()) + indices.score(pos, move)
}

func (h *History) ScoreNoisy(pos *board.Position, move board.Move) int32 {
	return h.noisy.get(pos.SideToMove, pos.Attacker(move), pos.Victim(move), move.To())
}

func (h *History) Update(pos *board.Position, indices ContIndices,
	depth int32, bestMove board.Move, quietsTried, noisiesTried *board.Movelist) {
	// TODO: replace movelist with a cheaper array
	if bestMove.IsNoisy() {
		h.applyNoisyBonus(pos, bestMove, h.noisy.bonus(depth))
	} else {
		h.applyQuietBonus(pos, indices, depth, bestMove)

		// penalize quiets that didn't cause beta cutoff
		for i := range quietsTried.Len {
			quiet := quietsTried.Moves[i].Move
			h.applyQuietMalus(pos, indices, depth, quiet)
		}
	}

	// penalize all noisies that didn't cause beta cutoff
	// regardless if the best move is quiet or noisy
	noisyMalus := h.noisy.malus(depth)
	for i := range noisiesTried.Len {
		h.applyNoisyBonus(pos, noisiesTried.Moves[i].Move, noisyMalus)
	}
}

func (h *History) applyQuietBonus(pos *board.Position, indices ContIndices,
	depth int32, move board.Move) {
	stm := pos.SideToMove
	from := move.From()
	to := move.To()
	attacker := pos.Attacker(move)

	h.Quiet.update(stm, from, to, h.Quiet.bonus(depth))
	indices.update(stm, attacker, to, depth, true)
}

func (h *History) applyQuietMalus(pos *board.Position, indices ContIndices,
	depth int32, move board.Move) {
	stm := pos.SideToMove
	from := move.From()
	to := move.To()
	attacker := pos.Attacker(move)

	h.Quiet.update(stm, from, to, h.Quiet.malus(depth))
	indices.update(stm, attacker, to, depth, false)
}

func (h *History) applyNoisyBonus(pos *board.Position, move board.Move, bonus int32) {
	h.noisy.update(pos.SideToMove, pos.Attacker(move), pos.Victim(move), move.To(), bonus)
}

func (h *History) ContEntry(pos *board.Position, move board.Move) *ContEntry {
	return &h.cont[pos.SideToMove][pos.Attacker(move)][move.To()]
}

func gravity(entry *int16, bonus, maxBonus, maxValue int32) {
	gravityWithDecay(entry, int32(*entry), bonus, maxBonus, maxValue)
}

func gravityWithDecay(entry *int16, decay, bonus, maxBonus, maxValue int32) {
	bonus = clampInt32(bonus, -maxBonus, maxBonus)
	decay = decay * absInt32(bonus) / maxValue
	*entry += int16(bonus - decay)
}

func clampInt32(v, low, high int32) int32 {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}

func absInt32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
