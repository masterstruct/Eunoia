package search

import (
	"math"
)

const (
	lmrMinDepth = 3
	lmrMinMoves = 2
	lmrMaxDepth = 63
	lmrMaxMoves = 63

	lmrQuietRedMinMoves = 4

	lmrQuietBase  = 0.94
	lmrQuietScale = 0.45
	lmrNoisyBase  = 0.4
	lmrNoisyScale = 0.28
)

// [0] - noisy; [1] - quiet
var lmrTable [2][lmrMaxDepth + 1][lmrMaxMoves + 1]int32

func init() {
	initLMRTable()
}

func initLMRTable() {
	for depth := range lmrTable[0] {
		for move := range lmrTable[0][depth] {
			if depth < lmrMinDepth-1 || move < lmrMinMoves {
				continue
			}
			lmrTable[0][depth][move] = computeLMR(depth, move, false) // noisy
			lmrTable[1][depth][move] = computeLMR(depth, move, true)  // quiet
		}
	}
}

func computeLMR(depth, move int, isQuiet bool) int32 {
	base := lmrNoisyBase
	scale := lmrNoisyScale
	if isQuiet {
		base = lmrQuietBase
		scale = lmrQuietScale
	}
	d := float64(depth)
	m := float64(move)

	return int32(base + scale*math.Log(d)*math.Log(m))
}

func getLMR(depth, searchedMoves int32, isQuiet bool) int32 {
	idx := 0
	if isQuiet {
		idx = 1
	}
	return lmrTable[idx][min(depth, lmrMaxDepth)][min(searchedMoves, lmrMaxMoves)]
}
