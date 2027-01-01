package history

import "github.com/masterstruct/Eunoia/internal/board"

const (
	corrSize = 16384

	corrMax      = 1024
	corrMaxBonus = corrMax / 4
)

// CorrHist buckets
const (
	corrPawn = iota
	corrMinor
	corrMajor
	corrWhite
	corrBlack

	numCorrBuckets
)

const (
	corrPawnWeight    = 64
	corrMinorWeight   = 64
	corrMajorWeight   = 64
	corrNonPawnWeight = 64
)

type CorrHist [numCorrBuckets][2][corrSize]int16 // [bucket][stm][hash]

func (h *CorrHist) get(stm board.Color, hash uint64, bucket int) int32 {
	return int32(h[bucket][stm][hash%corrSize])
}

func (h *CorrHist) update(stm board.Color, bucket int, hash uint64, bonus int32) {
	entry := &h[bucket][stm][hash%corrSize]
	gravity(entry, bonus, corrMaxBonus, corrMax)
}

func (h *CorrHist) Clear() {
	clear(h[:])
}

func (h *CorrHist) Correction(pos *board.Position) int32 {
	stm := pos.SideToMove

	corr := h.get(stm, pos.PawnHash, corrPawn) * corrPawnWeight
	corr += h.get(stm, pos.MinorHash, corrMinor) * corrMinorWeight
	corr += h.get(stm, pos.MajorHash, corrMajor) * corrMajorWeight
	corr += h.get(stm, pos.NonPawnHash[board.White], corrWhite) * corrNonPawnWeight
	corr += h.get(stm, pos.NonPawnHash[board.Black], corrBlack) * corrNonPawnWeight

	return corr / corrMax
}

func (h *CorrHist) Update(pos *board.Position, depth int32, score, staticEval int32) {
	stm := pos.SideToMove
	bonus := corrBonus(score-staticEval, depth)

	h.update(stm, corrPawn, pos.PawnHash, bonus)
	h.update(stm, corrMinor, pos.MinorHash, bonus)
	h.update(stm, corrMajor, pos.MajorHash, bonus)
	h.update(stm, corrWhite, pos.NonPawnHash[board.White], bonus)
	h.update(stm, corrBlack, pos.NonPawnHash[board.Black], bonus)
}

func corrBonus(diff int32, depth int32) int32 {
	return (diff * depth) / 8
}
